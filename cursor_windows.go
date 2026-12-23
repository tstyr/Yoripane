package main

import (
	"time"
	"unsafe"
)

// Windows moves the one shared mouse pointer to an injected contact, and an
// application without touch support then receives emulated clicks there. After
// the gesture we put the pointer back where the person at the PC left it.
// The delay lets the emulated click arrive before the pointer leaves.
const cursorSettle = 120 * time.Millisecond

type cursorKeeper struct {
	home  pixel
	away  bool // home is waiting to be restored
	timer *time.Timer
	get   func() (pixel, bool)
	set   func(pixel)
}

func (s screen) contains(p pixel) bool {
	return p.X >= s.X && p.X < s.X+s.W && p.Y >= s.Y && p.Y < s.Y+s.H
}
func (k *cursorKeeper) position() (pixel, bool) {
	if k.get != nil {
		return k.get()
	}
	var p pixel
	return p, winCall("GetCursorPos", uintptr(unsafe.Pointer(&p))) != 0
}
func (k *cursorKeeper) move(p pixel) {
	if k.set != nil {
		k.set(p)
		return
	}
	winCall("SetCursorPos", uintptr(p.X), uintptr(p.Y))
}
func (k *cursorKeeper) cancel() {
	if k.timer != nil {
		k.timer.Stop()
		k.timer = nil
	}
}

// begin runs before the first contact. During a double tap the pointer is still
// on the shared screen, so the position from the first tap is kept.
func (k *cursorKeeper) begin(s screen) {
	k.cancel()
	if p, ok := k.position(); ok && !s.contains(p) {
		k.home, k.away = p, true
	}
}

// restore leaves the pointer alone if someone already moved it off the screen.
func (k *cursorKeeper) restore(s screen) {
	k.cancel()
	if !k.away {
		return
	}
	k.away = false
	if p, ok := k.position(); ok && s.contains(p) {
		k.move(k.home)
	}
}

// parkCursor restores the pointer once the current gesture has settled.
func (c *controls) parkCursor() {
	if !c.cursor.away {
		return
	}
	c.cursor.cancel()
	var timer *time.Timer
	timer = time.AfterFunc(cursorSettle, func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.cursor.timer == timer {
			c.cursor.restore(c.target)
		}
	})
	c.cursor.timer = timer
}
