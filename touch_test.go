package main

import (
	"errors"
	"testing"
	"unsafe"
)

func TestWindowsTouchABI(t *testing.T) {
	if unsafe.Sizeof(pointerInfo{}) != 96 || unsafe.Sizeof(touchInfo{}) != 144 || unsafe.Offsetof(pointerInfo{}.Point) != 32 || unsafe.Offsetof(touchInfo{}.Area) != 104 {
		t.Fatal("invalid Windows touch layout")
	}
}
func TestTouchGesture(t *testing.T) {
	s := screen{X: -1920, Y: 30, W: 1920, H: 1080}
	var old contacts
	var got []touchInfo
	send := func(frame []touchInfo) error { got = frame; return nil }
	step := func(p [][]uint16, cancel bool, flags ...uint32) {
		t.Helper()
		n, e := parseContacts(s, p)
		if e != nil {
			t.Fatal(e)
		}
		if e = old.submit(n, s, cancel, send); e != nil {
			t.Fatal(e)
		}
		if len(got) != len(flags) {
			t.Fatal("wrong contact count")
		}
		for i, f := range flags {
			if got[i].Info.Flags != f || got[i].Info.Type != 2 {
				t.Fatal(got[i])
			}
		}
	}
	step([][]uint16{{9, 0, 0}}, false, contactDown)
	if got[0].Info.ID != 10 || got[0].Info.Point != (pixel{-1920, 30}) {
		t.Fatal(got)
	}
	step([][]uint16{{9, 0, 0}, {2, 65535, 65535}}, false, contactDown, contactUpdate)
	if got[0].Info.ID != 3 || got[0].Info.Point != (pixel{-1, 1109}) {
		t.Fatal(got)
	}
	step([][]uint16{{2, 1200, 3400}}, false, contactUpdate, contactUp)
	if got[1].Info.Point != (pixel{-1920, 30}) {
		t.Fatal("up did not retain point")
	}
	step([][]uint16{}, true, contactUp|canceled)
	if old != (contacts{}) {
		t.Fatal("stuck fingers")
	}
}
func TestTouchInvalid(t *testing.T) {
	s := screen{W: 1024, H: 768}
	for _, data := range [][][]uint16{nil, {{1, 2}}, {{10, 1, 1}}, {{2, 0, 0}, {2, 1, 1}}, make([][]uint16, 11)} {
		if _, e := parseContacts(s, data); e == nil {
			t.Fatal("accepted bad input")
		}
	}
	var old contacts
	next, _ := parseContacts(s, [][]uint16{{0, 300, 400}})
	e := old.submit(next, s, false, func([]touchInfo) error { return errors.New("test") })
	if e == nil || old != (contacts{}) {
		t.Fatal("committed failed frame")
	}
}
