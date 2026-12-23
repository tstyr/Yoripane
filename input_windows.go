package main

import (
	"encoding/json"
	"sync"
	"time"
	"unicode/utf16"
	"unsafe"
)

type controls struct {
	mu            sync.Mutex
	target        screen
	allowed, held bool
	fingers       contacts
	timeout       *time.Timer
	failure       string
}
type event struct {
	Kind, Text  string
	Points      [][]uint16
	X, Y, Delta float64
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
func key(vk, scan uint16, flags uint32) {
	k := [2]keyInput{{Type: 1, VK: vk, Scan: scan, Flags: flags}, {Type: 1, VK: vk, Scan: scan, Flags: flags | 2}}
	sendInput.Call(2, uintptr(unsafe.Pointer(&k[0])), unsafe.Sizeof(k[0]))
}
func (c *controls) setScreen(s screen) { c.mu.Lock(); defer c.mu.Unlock(); c.target = s }
func (c *controls) enabled() bool      { c.mu.Lock(); defer c.mu.Unlock(); return c.allowed }
func (c *controls) release() {
	c.clearTouch()
	if c.held {
		mouse(0, 0, 0, 4)
		c.held = false
	}
}
func (c *controls) allow(on bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if on {
		c.failure = ""
	}
	c.allowed = on && c.target.Handle != 0
	if !c.allowed {
		c.release()
	}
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
		return
	}
	switch e.Kind {
	case "touch":
		c.touch(e.Points)
	case "text", "key":
		w, _, _ := foreground.Call()
		h, _, _ := windowMonitor.Call(w, 0)
		if h != s.Handle {
			return
		}
		if e.Kind == "text" && len(e.Text) <= 64 {
			for _, r := range utf16.Encode([]rune(e.Text)) {
				if r >= 32 {
					key(0, r, 4)
				}
			}
		}
		if e.Kind == "key" {
			vk := map[string]uint16{"Enter": 13, "Backspace": 8, "Tab": 9, "ArrowLeft": 37, "ArrowRight": 39, "ArrowDown": 40, "ArrowUp": 38, "Escape": 27}[e.Text]
			if vk != 0 {
				key(vk, 0, 0)
			}
		}
	case "move", "down", "up", "wheel":
		if e.X < 0 || e.X > 1 || e.Y < 0 || e.Y > 1 {
			return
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
	}
}
