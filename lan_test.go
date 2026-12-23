package main

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLANGate(t *testing.T) {
	h := &host{lan: true, port: 48199}
	h.rotate()
	nets := func() networks {
		return networks{{IP: net.IPv4(192, 168, 50, 20), Mask: net.CIDRMask(24, 32)}}
	}
	gate := h.lanGate(nets, h.client())
	const own = "192.168.50.20:48199"
	for _, tc := range []struct {
		name, method, local, remote, host, origin string
		want                                      int
	}{
		{"page", "GET", "192.168.50.20", "192.168.50.21:5000", own, "", 200},
		{"other subnet", "GET", "192.168.50.20", "192.168.51.21:5000", own, "", 403},
		{"public", "GET", "192.168.50.20", "8.8.8.8:5000", own, "", 403},
		{"loopback", "GET", "127.0.0.1", "127.0.0.1:5000", "127.0.0.1:48199", "", 403},
		{"unlisted adapter", "GET", "192.168.60.20", "192.168.50.21:5000", "192.168.60.20:48199", "", 403},
		{"rebinding", "GET", "192.168.50.20", "192.168.50.21:5000", "evil.example:48199", "", 403},
		{"foreign origin", "POST", "192.168.50.20", "192.168.50.21:5000", own, "http://evil.example", 403},
		{"own origin", "POST", "192.168.50.20", "192.168.50.21:5000", own, "http://" + own, 400},
	} {
		target := "/"
		if tc.method == "POST" {
			target = "/v1/connect"
		}
		r := httptest.NewRequest(tc.method, target, nil)
		r = r.WithContext(context.WithValue(r.Context(), http.LocalAddrContextKey, &net.TCPAddr{IP: net.ParseIP(tc.local), Port: 48199}))
		r.RemoteAddr, r.Host = tc.remote, tc.host
		if tc.origin != "" {
			r.Header.Set("Origin", tc.origin)
		}
		w := httptest.NewRecorder()
		gate.ServeHTTP(w, r)
		if w.Code != tc.want {
			t.Errorf("%s: %d", tc.name, w.Code)
		}
		if tc.name == "page" && !strings.Contains(w.Body.String(), `data-lan="yes"`) {
			t.Error("receiver page is not in LAN mode")
		}
	}
	w := httptest.NewRecorder()
	h.client().ServeHTTP(w, httptest.NewRequest("GET", "/host.js", nil))
	if w.Code != 404 {
		t.Fatal("admin files exposed")
	}
}
