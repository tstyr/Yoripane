package main

import (
	"encoding/json"
	"sync"
	"time"
	"unsafe"
)

type controls struct {
	mu            sync.Mutex
	target        screen
	allowed, held bool
	fingers       contacts
	timeout       *time.Timer
	failure       string
	cursor        cursorKeeper
	notify        func(string)
}
type event struct {
	Kind, Text, Mods string
	Points           [][]uint16
	X, Y, Delta      float64
	Touch            bool // a finger or pen in mouse emulation mode
}

var sendInput = user.NewProc("SendInput")
var metrics = user.NewProc("GetSystemMetrics")
var foreground = user.NewProc("GetForegroundWindow")
var windowMonitor = user.NewProc("MonitorFromWindow")

type mouseInput struct {
	Type, Padding     uint32
	X, Y              int32
	Data, Flags, Time uint32
	Extra             uintptr
}
type keyInput struct {
	Type, Padding uint32
	VK, Scan      uint16
	Flags, Time   uint32
	Extra         uintptr
	Reserved      uint64
}

func mouse(x, y int32, data, flags uint32) bool {
	m := mouseInput{X: x, Y: y, Data: data, Flags: flags}
	n, _, _ := sendInput.Call(1, uintptr(unsafe.Pointer(&m)), unsafe.Sizeof(m))
	return n == 1
}
func (c *controls) setScreen(s screen) { c.mu.Lock(); defer c.mu.Unlock(); c.target = s }
func (c *controls) enabled() bool      { c.mu.Lock(); defer c.mu.Unlock(); return c.allowed }

// listen reports permission changes and undelivered typing to the receiver.
func (c *controls) listen(f func(string)) { c.mu.Lock(); defer c.mu.Unlock(); c.notify = f }
func (c *controls) tell(message string) {
	if c.notify != nil {
		c.notify(message)
	}
}
func (c *controls) release() {
	c.clearTouch()
	if c.held {
		mouse(0, 0, 0, 4)
		c.held = false
	}
	c.parkCursor()
}
func (c *controls) allow(on bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if on {
		c.failure = ""
	}
	c.allowed = on && c.target.Handle != 0
	if c.allowed {
		c.tell("input:on")
		return
	}
	c.release()
	c.cursor.restore(c.target) // The screen may disappear next, so do not wait.
	c.tell("input:off")
}
func metric(i uintptr) int32 { v, _, _ := metrics.Call(i); return int32(v) }
func coord(p float64, origin, size, start, extent int32) int32 {
	pixel := int32(p*float64(size-1)+.5) + origin - start
	return int32((float64(pixel) + .5) * 65536 / float64(extent))
}
func (c *controls) handle(raw []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.allowed {
		return
	}
	var e event
	if json.Unmarshal(raw, &e) != nil {
		return
	}
	if e.Kind == "release" {
		c.release()
		return
	}
	s := c.target
	if check, err := monitor(s.Name); err != nil || s != check {
		c.allowed = false
		c.release()
		c.tell("input:off")
		return
	}
	switch e.Kind {
	case "touch":
		c.touch(e.Points)
	case "text", "key":
		w, _, _ := foreground.Call()
		h, _, _ := windowMonitor.Call(w, 0)
		if h != s.Handle {
			c.tell("input:elsewhere")
			return
		}
		if e.Kind == "text" {
			press(typed(e.Text))
		} else {
			press(chord(e.Text, e.Mods))
		}
	case "move", "down", "up", "wheel":
		if e.X < 0 || e.X > 1 || e.Y < 0 || e.Y > 1 {
			return
		}
		if e.Touch {
			c.cursor.begin(s)
		}
		x := coord(e.X, s.X, s.W, metric(76), metric(78))
		y := coord(e.Y, s.Y, s.H, metric(77), metric(79))
		flags := uint32(0xc001)
		if e.Kind == "down" && !c.held {
			flags |= 2
		}
		if e.Kind == "up" && c.held {
			flags |= 4
		}
		if mouse(x, y, 0, flags) {
			if e.Kind == "down" {
				c.held = true
			}
			if e.Kind == "up" {
				c.held = false
			}
			if e.Kind == "wheel" && e.Delta != 0 {
				d := int32(120)
				if e.Delta > 0 {
					d = -120
				}
				mouse(0, 0, uint32(d), 0x800)
			}
		}
		if e.Touch && !c.held {
			c.parkCursor()
		}
	}
}
