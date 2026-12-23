package main

import (
	"testing"
	"time"
)

type fakeCursor struct {
	at    pixel
	moves int
}

func (f *fakeCursor) keeper() cursorKeeper {
	return cursorKeeper{
		get: func() (pixel, bool) { return f.at, true },
		set: func(p pixel) { f.at = p; f.moves++ },
	}
}

var side = screen{X: 1920, W: 1920, H: 1080}

func TestCursorReturnsAfterTouch(t *testing.T) {
	f := &fakeCursor{at: pixel{300, 400}}
	k := f.keeper()
	k.begin(side)
	f.at = pixel{2500, 500} // Windows follows the contact.
	k.begin(side)           // Second tap before the pointer went back.
	k.restore(side)
	if f.at != (pixel{300, 400}) || f.moves != 1 {
		t.Fatal("pointer did not return to the first position", f)
	}
	f.at = pixel{2500, 500}
	k.restore(side)
	if f.moves != 1 {
		t.Fatal("restored twice")
	}
}
func TestCursorRespectsLocalUse(t *testing.T) {
	f := &fakeCursor{at: pixel{300, 400}}
	k := f.keeper()
	k.begin(side)
	f.at = pixel{900, 100} // The person at the PC moved the mouse meanwhile.
	k.restore(side)
	if f.moves != 0 {
		t.Fatal("overrode local movement")
	}
	k.begin(side)
	f.at = pixel{700, 700}
	k.begin(side)
	f.at = pixel{2000, 10}
	k.restore(side)
	if f.at != (pixel{700, 700}) {
		t.Fatal("used a stale position", f.at)
	}
	f = &fakeCursor{at: pixel{2000, 20}}
	k = f.keeper()
	k.begin(side)
	k.restore(side)
	if f.moves != 0 {
		t.Fatal("moved a pointer that was already on the shared screen")
	}
}
func TestCursorParkAndRevoke(t *testing.T) {
	f := &fakeCursor{at: pixel{300, 400}}
	c := &controls{target: side, cursor: f.keeper()}
	c.mu.Lock()
	c.cursor.begin(side)
	f.at = pixel{2500, 500}
	c.parkCursor()
	early := f.moves
	c.mu.Unlock()
	time.Sleep(cursorSettle + 150*time.Millisecond)
	c.mu.Lock()
	if early != 0 || f.at != (pixel{300, 400}) {
		t.Fatal("pointer was not parked after the gesture settled")
	}
	c.cursor.begin(side)
	f.at = pixel{2500, 500}
	c.mu.Unlock()
	var told string
	c.listen(func(m string) { told = m })
	c.allow(false)
	if f.at != (pixel{300, 400}) || told != "input:off" {
		t.Fatal("revoking input left the pointer behind")
	}
}
