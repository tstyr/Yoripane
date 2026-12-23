package main

import (
	"os"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// This sends one real Windows touch to its own small window and moves the mouse
// pointer, so it only runs on request. Use a disposable desktop such as CI.
func TestDesktopCursor(t *testing.T) {
	if os.Getenv("YORIPANE_DESKTOP") != "1" {
		t.Skip("set YORIPANE_DESKTOP=1 on a disposable desktop")
	}
	winCall("SetProcessDpiAwarenessContext", ^uintptr(3))
	target := screen{X: 420, Y: 260, W: 300, H: 260}
	var clicks atomic.Int32
	var where atomic.Int64
	ready, done := make(chan uintptr, 1), make(chan struct{})
	go func() {
		defer close(done)
		runtime.LockOSThread()
		proc := windows.NewCallback(func(hwnd uintptr, id uint32, w, l uintptr) uintptr {
			switch id {
			case 0x202: // WM_LBUTTONUP, emulated for a window without touch support
				var p pixel
				p.X, p.Y = int32(int16(l)), int32(int16(l>>16))
				winCall("ClientToScreen", hwnd, uintptr(unsafe.Pointer(&p)))
				where.Store(int64(p.X)<<32 | int64(uint32(p.Y)))
				clicks.Add(1)
			case 0x10:
				winCall("DestroyWindow", hwnd)
				return 0
			case 2:
				winCall("PostQuitMessage", 0)
				return 0
			}
			return winCall("DefWindowProcW", hwnd, uintptr(id), w, l)
		})
		cls := winClass{Callback: proc, Name: wide("YoripaneDesktopTest")}
		cls.Size = uint32(unsafe.Sizeof(cls))
		winCall("RegisterClassExW", uintptr(unsafe.Pointer(&cls)))
		hwnd := winCall("CreateWindowExW", 8, uintptr(unsafe.Pointer(cls.Name)), 0, 0x90000000, uintptr(target.X), uintptr(target.Y), uintptr(target.W), uintptr(target.H), 0, 0, 0, 0)
		ready <- hwnd
		var msg winMessage
		for hwnd != 0 && int32(winCall("GetMessageW", uintptr(unsafe.Pointer(&msg)), 0, 0, 0)) > 0 {
			winCall("TranslateMessage", uintptr(unsafe.Pointer(&msg)))
			winCall("DispatchMessageW", uintptr(unsafe.Pointer(&msg)))
		}
	}()
	hwnd := <-ready
	if hwnd == 0 {
		t.Fatal("no interactive desktop")
	}
	defer func() { winCall("PostMessageW", hwnd, 0x10, 0, 0); <-done }()
	time.Sleep(300 * time.Millisecond)

	var real cursorKeeper
	home := pixel{60, 70}
	middle := [][]uint16{{0, 32768, 32768}}
	reset := func() {
		real.move(home)
		time.Sleep(100 * time.Millisecond)
		if p, ok := real.position(); !ok || p != home {
			t.Fatal("cannot place the pointer", p)
		}
		clicks.Store(0)
	}

	// Without the keeper, the tap takes the pointer. This is the reported problem.
	reset()
	next, _ := parseContacts(target, middle)
	var old contacts
	if err := old.submit(next, target, false, windowsTouch); err != nil {
		t.Fatal("touch injection: ", err)
	}
	time.Sleep(60 * time.Millisecond)
	if err := old.submit(contacts{}, target, false, windowsTouch); err != nil {
		t.Fatal(err)
	}
	time.Sleep(500 * time.Millisecond)
	p, _ := real.position()
	t.Logf("untreated tap: pointer %v, clicks %d", p, clicks.Load())
	if !target.contains(p) {
		t.Fatal("the tap did not move the pointer, so this desktop cannot reproduce the problem")
	}

	c := &controls{target: target, allowed: true}
	tap := func() {
		c.mu.Lock()
		c.touch(middle)
		c.mu.Unlock()
		time.Sleep(60 * time.Millisecond)
		c.mu.Lock()
		c.touch([][]uint16{})
		c.mu.Unlock()
	}
	for _, taps := range []int32{1, 2} {
		reset()
		for range taps {
			tap()
			time.Sleep(50 * time.Millisecond)
		}
		time.Sleep(500 * time.Millisecond)
		p, _ = real.position()
		v := where.Load()
		at := pixel{int32(v >> 32), int32(v)}
		t.Logf("%d tap(s): pointer %v, clicks %d at %v", taps, p, clicks.Load(), at)
		if p != home {
			t.Error("pointer did not return")
		}
		if clicks.Load() != taps || !target.contains(at) {
			t.Error("restoring the pointer disturbed the tap")
		}
	}
	if c.problem() != "" {
		t.Error(c.problem())
	}
}
