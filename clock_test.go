package main

import (
	"strings"
	"testing"
	"time"
)

func TestVariableFrameClock(t *testing.T) {
	var v videoClock
	now := time.Now()
	frame := append([]byte{0, 0, 0, 1, 101}, make([]byte, 3000)...)
	a := v.packets(now, frame)
	b := v.packets(now.Add(3*time.Second), frame)
	c := v.packets(now.Add(3*time.Second), frame)
	if len(a) < 2 || a[0].Timestamp != a[len(a)-1].Timestamp || !a[len(a)-1].Marker || b[0].Timestamp-a[0].Timestamp != 270000 || c[0].Timestamp-b[0].Timestamp != 1 {
		t.Fatal("invalid RTP timeline")
	}
}
func TestScaling(t *testing.T) {
	o := options{FPS: 60, Mbps: 6, Width: 1280, Encoder: "libx264"}
	for _, x := range []struct{ w, h, x, y int32 }{{1920, 1080, 1280, 720}, {1024, 768, 1024, 768}, {2360, 1640, 1280, 890}} {
		w, h := o.size(screen{W: x.w, H: x.h})
		if w != x.x || h != x.y {
			t.Fatal(w, h)
		}
	}
	a := strings.Join(o.args(screen{Handle: 12, W: 1920, H: 1080}, false), " ")
	if !strings.Contains(a, "hmonitor=12") || !strings.Contains(a, "width=1280:height=720") || !strings.Contains(a, "-bufsize 600k") {
		t.Fatal(a)
	}
}
