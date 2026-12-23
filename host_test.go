package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"github.com/pion/webrtc/v4/pkg/media"
	"io"
	"net"

	"net/http/httptest"
	"testing"
	"time"
	"unsafe"
)

func TestGuardABI(t *testing.T) {
	if unsafe.Sizeof(path{}) != 72 || unsafe.Sizeof(mode{}) != 64 || unsafe.Sizeof(targetName{}) != 420 || unsafe.Sizeof(sourceName{}) != 84 || unsafe.Sizeof(keyInput{}) != 40 || unsafe.Sizeof(mouseInput{}) != 40 {
		t.Fatal("bad Windows ABI")
	}
}
func TestLayout(t *testing.T) {
	old := config{[]path{{Flags: 1, Source: endpoint{ID: 1}}}, []mode{{Data: [12]uint32{1920, 1080}}}}
	changed := config{old.Paths, append([]mode(nil), old.Modes...)}
	if !changed.preserves(old) {
		t.Fatal("unchanged layout rejected")
	}
	changed.Modes[0].Data[3] = 99
	if changed.preserves(old) {
		t.Fatal("position change accepted")
	}
	if !isMTT("\\\\?\\DISPLAY#MTT1337#ABC") || isMTT("\\\\?\\DISPLAY#MTT13370#ABC") {
		t.Fatal("unsafe monitor filter")
	}
}
func TestGate(t *testing.T) {
	h := &host{}
	h.rotate()
	if h.authorize("wrong", "a") || h.authorize(h.code, "a") {
		t.Fatal("throttle")
	}
	h.lastAttempt = time.Time{}
	if !h.authorize(h.code, "a") {
		t.Fatal("valid code")
	}
	h.lastAttempt = time.Time{}
	h.expiry = time.Now().Add(-time.Second)
	if h.authorize(h.code, "a") {
		t.Fatal("expired")
	}
	h.peer = "a"
	h.ticket = token()
	if h.authorize(h.code, "a") || h.authorize(h.ticket, "b") || !h.authorize(h.ticket, "a") {
		t.Fatal("session binding")
	}
	h.reset()
	if h.ticket != "" || h.peer != "" {
		t.Fatal("revocation")
	}
}
func TestHTTP(t *testing.T) {
	h := &host{}
	h.rotate()
	const addr = "127.0.0.1:48222"
	const origin = "http://" + addr
	server := protected(addr, origin, h.admin("secret"))
	for _, tc := range []struct {
		host, from, auth string
		want             int
	}{
		{addr, origin, "secret", 200}, {addr, origin, "", 403}, {"evil", origin, "secret", 403}, {addr, "null", "secret", 403}, {addr, "https://site.invalid", "secret", 403},
	} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", origin+"/v1/status", nil)
		r.Host = tc.host
		r.Header.Set("Origin", tc.from)
		r.Header.Set("X-Admin", tc.auth)
		server.ServeHTTP(w, r)
		if w.Code != tc.want || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(tc)
		}
	}
	for _, ip := range []string{"8.8.8.8", "0.0.0.0", "::", "169.254.0.1"} {
		if localIP(net.ParseIP(ip)) {
			t.Fatal(ip)
		}
	}
	if !localIP(net.ParseIP("192.168.2.5")) {
		t.Fatal("private address")
	}
	w := httptest.NewRecorder()
	h.client().ServeHTTP(w, httptest.NewRequest("GET", "/host.js", nil))
	if w.Code != 404 {
		t.Fatal("admin files exposed")
	}
}
func TestCoordinates(t *testing.T) {
	for _, c := range []struct {
		x                                 float64
		origin, start, size, extent, want int32
	}{
		{0, -1920, -1920, 1920, 4480, 0}, {1, -1920, -1920, 1920, 4480, 1919}, {1, 2560, 0, 1920, 4480, 4479}, {0, 2560, 0, 1920, 4480, 2560},
	} {
		v := coord(c.x, c.origin, c.size, c.start, c.extent)
		if v*c.extent/65536 != c.want {
			t.Fatal(c, v)
		}
	}
}
func TestFrames(t *testing.T) {
	var b bytes.Buffer
	b.Write([]byte{'F', 'L', 'V', 1, 1, 0, 0, 0, 9, 0, 0, 0, 0})
	tag := func(payload []byte) {
		b.Write([]byte{9, 0, 0, byte(len(payload)), 0, 0, 0, 0, 0, 0, 0})
		b.Write(payload)
		binary.Write(&b, binary.BigEndian, uint32(11+len(payload)))
	}
	tag([]byte{23, 0, 0, 0, 0, 1, 66, 0, 31, 255, 225, 0, 2, 103, 7, 1, 0, 1, 104})
	tag([]byte{23, 1, 0, 0, 0, 0, 0, 0, 2, 101, 123})
	count := 0
	e := readFrames(&b, 60, func(m media.Sample) error {
		count++
		if !bytes.Equal(m.Data, []byte{0, 0, 0, 1, 103, 7, 0, 0, 0, 1, 104, 0, 0, 0, 1, 101, 123}) {
			t.Fatal(m.Data)
		}
		return nil
	})
	if !errors.Is(e, io.EOF) || count != 1 {
		t.Fatal(e, count)
	}
	if annexB([]byte{0, 0, 0, 3, 5}) == nil {
		t.Fatal("truncation")
	}
}
func TestDemoIsolation(t *testing.T) {
	var c controls
	c.allow(true)
	if c.enabled() {
		t.Fatal("input without display")
	}
	o := options{FPS: 60, Mbps: 14, Encoder: "auto"}
	if err := o.stream(t.Context(), screen{}, nil, nil); err == nil {
		t.Fatal("capture without monitor")
	}
}
