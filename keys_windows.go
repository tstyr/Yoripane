package main

import (
	"strings"
	"unicode/utf16"
	"unicode/utf8"
	"unsafe"
)

const (
	keyExtended = 1
	keyUp       = 2
	keyUnicode  = 4
	maxText     = 128
)

// The receiver can only name these keys. The second value marks extended keys,
// which Windows would otherwise read as the number pad while Shift is down.
var namedKeys = map[string][2]uint16{
	"Enter": {13}, "Backspace": {8}, "Tab": {9}, "Escape": {27},
	"ArrowLeft": {37, 1}, "ArrowUp": {38, 1}, "ArrowRight": {39, 1}, "ArrowDown": {40, 1},
	"PageUp": {33, 1}, "PageDown": {34, 1}, "End": {35, 1}, "Home": {36, 1}, "Delete": {46, 1},
}
var modifierKeys = []struct {
	name string
	vk   uint16
}{{"c", 17}, {"a", 18}, {"s", 16}}

// chord builds one uninterrupted press, including its modifiers. A letter or
// digit is only accepted together with a modifier. Plain characters are text.
func chord(name, mods string) []keyInput {
	k, ok := namedKeys[name]
	if !ok {
		if len(name) != 1 || mods == "" {
			return nil
		}
		r := strings.ToUpper(name)[0]
		if (r < 'A' || r > 'Z') && (r < '0' || r > '9') {
			return nil
		}
		k = [2]uint16{uint16(r)}
	}
	if strings.Trim(mods, "cas") != "" || len(mods) > len(modifierKeys) {
		return nil
	}
	var down, up []keyInput
	for _, m := range modifierKeys {
		if strings.Contains(mods, m.name) {
			down = append(down, keyInput{Type: 1, VK: m.vk})
			up = append([]keyInput{{Type: 1, VK: m.vk, Flags: keyUp}}, up...)
		}
	}
	flags := uint32(k[1]) * keyExtended
	down = append(down, keyInput{Type: 1, VK: k[0], Flags: flags}, keyInput{Type: 1, VK: k[0], Flags: flags | keyUp})
	return append(down, up...)
}

// typed counts characters, not bytes, so Japanese gets the same limit as ASCII.
func typed(text string) []keyInput {
	if !utf8.ValidString(text) || utf8.RuneCountInString(text) > maxText {
		return nil
	}
	var out []keyInput
	for _, r := range utf16.Encode([]rune(text)) {
		if r >= 32 && r != 127 {
			out = append(out, keyInput{Type: 1, Scan: r, Flags: keyUnicode}, keyInput{Type: 1, Scan: r, Flags: keyUnicode | keyUp})
		}
	}
	return out
}
func press(keys []keyInput) {
	if len(keys) > 0 {
		sendInput.Call(uintptr(len(keys)), uintptr(unsafe.Pointer(&keys[0])), unsafe.Sizeof(keys[0]))
	}
}
