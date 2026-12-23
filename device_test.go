package main

import (
	"bufio"
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

type panelState struct {
	Clicks int
	Text   string
	X, Y   int32
}

// This leases the real virtual display from a built executable and sends the
// same messages as the tablet. It takes over the desktop. Video is not covered.
func TestVirtualDisplayInput(t *testing.T) {
	exe := os.Getenv("YORIPANE_DEVICE")
	if exe == "" {
		t.Skip("set YORIPANE_DEVICE to Yoripane.exe on a disposable PC with the virtual display")
	}
	winCall("SetProcessDpiAwarenessContext", ^uintptr(3))
	guard := exec.Command(exe, "-guard")
	guard.Stderr = os.Stderr
	hold, _ := guard.StdinPipe()
	out, _ := guard.StdoutPipe()
	if err := guard.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { hold.Close(); guard.Wait() }()
	var s screen
	line, err := bufio.NewReader(out).ReadBytes('\n')
	if err != nil || json.Unmarshal(line, &s) != nil {
		t.Fatal("virtual display did not start: ", err)
	}
	t.Logf("virtual display %dx%d at %d,%d", s.W, s.H, s.X, s.Y)

	const file = "scratch/device.json"
	os.Remove(file)
	panel := exec.Command("pwsh", "-NoProfile", "-File", "scripts/device-panel.ps1")
	panel.Stderr = os.Stderr
	if err := panel.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { panel.Process.Kill(); panel.Wait() }()
	read := func() (p panelState, ok bool) {
		b, e := os.ReadFile(file)
		return p, e == nil && json.Unmarshal(b, &p) == nil
	}
	until := func(what string, ok func(panelState) bool) {
		t.Helper()
		var last panelState
		for range 200 {
			if p, valid := read(); valid {
				if last = p; ok(p) {
					return
				}
			}
			time.Sleep(100 * time.Millisecond)
		}
		t.Fatalf("%s: %+v", what, last)
	}
	home := func(p panelState) bool { return p.X == 200 && p.Y == 200 }
	until("panel", home)
	time.Sleep(time.Second)

	var told []string
	c := &controls{}
	c.listen(func(m string) { told = append(told, m) })
	c.setScreen(s)
	tap := func() {
		c.handle([]byte(`{"kind":"touch","points":[[0,32768,32768]]}`))
		time.Sleep(60 * time.Millisecond)
		c.handle([]byte(`{"kind":"touch","points":[]}`))
	}
	send := func(kind, text, mods string) {
		b, _ := json.Marshal(map[string]string{"kind": kind, "text": text, "mods": mods})
		c.handle(b)
		time.Sleep(40 * time.Millisecond)
	}
	tap()
	time.Sleep(500 * time.Millisecond)
	if p, _ := read(); p.Clicks != 0 || !home(p) {
		t.Fatal("input worked without permission")
	}
	c.allow(true)
	tap()
	until("tap", func(p panelState) bool { return p.Clicks == 1 })
	until("pointer after tap", home)
	want := "日本語" + strings.Repeat("長い文章も消えません。", 5) + "😀"
	send("text", want, "")
	until("Japanese text", func(p panelState) bool { return p.Text == want })
	send("key", "a", "c")
	send("text", "xyz", "")
	send("key", "Backspace", "")
	send("key", "ArrowLeft", "")
	send("text", "1", "")
	send("key", "Home", "s")
	send("text", "2", "")
	until("keys and shortcuts", func(p panelState) bool { return p.Text == "2y" && home(p) })
	c.allow(false)
	if strings.Join(told, " ") != "input:on input:off" || c.problem() != "" {
		t.Fatal(told, c.problem())
	}
}
