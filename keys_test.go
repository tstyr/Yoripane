package main

import (
	"strings"
	"testing"
)

func TestTypedText(t *testing.T) {
	long := strings.Repeat("あ", maxText)
	if n := len(typed(long)); n != 2*maxText {
		t.Fatal("dropped Japanese text", n)
	}
	if typed(long+"あ") != nil || typed("\xff") != nil {
		t.Fatal("accepted invalid text")
	}
	if n := len(typed("😀\n\x7f")); n != 4 {
		t.Fatal("surrogates or control characters", n)
	}
}
func TestChord(t *testing.T) {
	got := chord("ArrowLeft", "cs")
	want := []keyInput{{Type: 1, VK: 17}, {Type: 1, VK: 16}, {Type: 1, VK: 37, Flags: 1}, {Type: 1, VK: 37, Flags: 3}, {Type: 1, VK: 16, Flags: 2}, {Type: 1, VK: 17, Flags: 2}}
	if len(got) != len(want) {
		t.Fatal(got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatal(i, got[i])
		}
	}
	if k := chord("z", "c"); len(k) != 4 || k[1].VK != 'Z' {
		t.Fatal(k)
	}
	for _, bad := range [][2]string{{"z", ""}, {"é", "c"}, {"F4", "a"}, {"LWin", ""}, {"Enter", "w"}, {"Enter", "cccc"}, {"", "c"}, {";", "c"}} {
		if chord(bad[0], bad[1]) != nil {
			t.Fatal("accepted", bad)
		}
	}
}
