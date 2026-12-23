package main

import (
	"errors"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

const (
	maxFingers    = 10
	touchType     = 2
	contactDown   = 0x10000 | 0x06
	contactUpdate = 0x20000 | 0x06
	contactUp     = 0x40000
	canceled      = 0x8000
)

type pixel struct{ X, Y int32 }

// Layout from winuser.h (Windows x64). Windows assigns timestamps.
type pointerInfo struct {
	Type, ID, Frame, Flags            uint32
	Device, Window                    uintptr
	Point, Himetric, Raw, RawHimetric pixel
	Time, History, Input, Keys        uint32
	Performance                       uint64
	Button                            uint32
}
type touchInfo struct {
	Info                  pointerInfo
	Flags, Mask           uint32
	Area, RawArea         rect
	Orientation, Pressure uint32
}
type finger struct {
	active bool
	point  pixel
}
type contacts [maxFingers]finger
type touchSink func([]touchInfo) error

var initTouch = user.NewProc("InitializeTouchInjection")
var injectTouch = user.NewProc("InjectTouchInput")
var startTouch = sync.OnceValue(func() error {
	if ok, _, err := initTouch.Call(maxFingers, 1); ok == 0 {
		return err
	}
	return nil
})

func windowsTouch(frame []touchInfo) error {
	if err := startTouch(); err != nil {
		return err
	}
	for range 4 {
		ok, _, err := injectTouch.Call(uintptr(len(frame)), uintptr(unsafe.Pointer(&frame[0])))
		if ok != 0 {
			return nil
		}
		if !errors.Is(err, syscall.Errno(21)) {
			return err
		} // ERROR_NOT_READY: frame too close to the previous one.
		time.Sleep(time.Millisecond)
	}
	return syscall.Errno(21)
}

func parseContacts(s screen, points [][]uint16) (contacts, error) {
	var next contacts
	if len(points) > maxFingers || points == nil || s.W < 1 || s.H < 1 {
		return next, errors.New("invalid touch frame")
	}
	for _, p := range points {
		if len(p) != 3 || p[0] >= maxFingers || next[p[0]].active {
			return contacts{}, errors.New("invalid touch slot")
		}
		next[p[0]] = finger{true, pixel{
			s.X + int32((int64(p[1])*int64(s.W-1)+32767)/65535),
			s.Y + int32((int64(p[2])*int64(s.H-1)+32767)/65535),
		}}
	}
	return next, nil
}

// Each call carries every contact. A lift uses its last submitted coordinate,
// including when other fingers continue to move.
func (old *contacts) submit(next contacts, screen screen, cancel bool, sink touchSink) error {
	var frame []touchInfo
	for i, prev := range old {
		cur := next[i]
		if !prev.active && !cur.active {
			continue
		}
		point := cur.point
		flags := uint32(contactUpdate)
		switch {
		case !cur.active:
			point = prev.point
			flags = contactUp
			if cancel {
				flags |= canceled
			}
		case !prev.active:
			flags = contactDown
		}
		frame = append(frame, touchInfo{
			Info: pointerInfo{Type: touchType, ID: uint32(i + 1), Flags: flags, Point: point},
			Mask: 1, Area: rect{max(screen.X, point.X-3), max(screen.Y, point.Y-3), min(screen.X+screen.W, point.X+4), min(screen.Y+screen.H, point.Y+4)},
		})
	}
	if len(frame) > 0 {
		if err := sink(frame); err != nil {
			return err
		}
	}
	*old = next
	return nil
}
func (c *controls) clearTouch() {
	if c.timeout != nil {
		c.timeout.Stop()
		c.timeout = nil
	}
	if c.fingers != (contacts{}) {
		_ = c.fingers.submit(contacts{}, c.target, true, windowsTouch)
		c.fingers = contacts{}
		c.parkCursor()
	}
}
func (c *controls) touch(points [][]uint16) {
	next, err := parseContacts(c.target, points)
	if err != nil {
		c.clearTouch()
		return
	}
	if c.fingers == (contacts{}) && next != (contacts{}) {
		c.cursor.begin(c.target)
	}
	if err = c.fingers.submit(next, c.target, false, windowsTouch); err != nil {
		c.allowed = false
		c.release()
		c.tell("input:off")
		c.failure = "Windows rejected touch input. Check the display or relaunch with -mouse-touch."
		return
	}
	if c.timeout != nil {
		c.timeout.Stop()
		c.timeout = nil
	}
	if next == (contacts{}) {
		c.parkCursor()
		return
	}
	// If a browser loses a pointer-up, stop the gesture without committing a tap.
	var timer *time.Timer
	timer = time.AfterFunc(800*time.Millisecond, func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.timeout == timer {
			c.clearTouch()
		}
	})
	c.timeout = timer
}
func (c *controls) problem() string { c.mu.Lock(); defer c.mu.Unlock(); return c.failure }
