package main

import (
	"bytes"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHostedEnvelope(t *testing.T) {
	key := make([]byte, 16)
	payload := []byte("test offer")
	packet, err := seal(key, "offer/one", payload)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := unseal(key, "offer/one", packet)
	if err != nil || !bytes.Equal(raw, payload) {
		t.Fatal("round trip failed")
	}
	for _, label := range []string{"answer/one", "offer/two"} {
		if _, err := unseal(key, label, packet); err == nil {
			t.Fatal("accepted mismatched label")
		}
	}
	p, err := base64.RawURLEncoding.DecodeString(packet)
	if err != nil {
		t.Fatal(err)
	}
	p[len(p)-1] ^= 1
	for _, message := range []string{"", "?", base64.RawURLEncoding.EncodeToString(p)} {
		if _, err := unseal(key, "offer/one", message); err == nil {
			t.Fatal("accepted altered envelope")
		}
	}
}

func TestPairingFileAndTrust(t *testing.T) {
	dir := t.TempDir()
	const site = "https://example.org"
	const peer = "192.168.50.24"
	load := func() *link {
		l, err := newLink(site, peer, dir)
		if err != nil {
			t.Fatal(err)
		}
		return l
	}
	l := load()
	initial := l.code()
	if len(initial) != 26 || l.rememberInput || strings.Contains(l.endpoint(), initial) {
		t.Fatal("unexpected pairing defaults")
	}
	if err := l.store(l.secret, true); err != nil {
		t.Fatal(err)
	}
	l = load()
	if l.code() != initial || !l.rememberInput {
		t.Fatal("pairing did not persist")
	}
	if err := l.rotate(); err != nil {
		t.Fatal(err)
	}
	l = load()
	if l.code() == initial || l.rememberInput {
		t.Fatal("revocation failed")
	}
	for _, url := range []string{"http://example.org", "https://user@example.org", site + "/path", site + "?query", site + "#key"} {
		if _, err := newLink(url, peer, dir); err == nil {
			t.Error("invalid site accepted")
		}
	}
	if _, err := newLink(site, "203.0.113.7", dir); err == nil {
		t.Error("accepted public peer")
	}
}

func TestTrustRequiresLiveSession(t *testing.T) {
	h := &host{link: &link{secret: make([]byte, 16)}}
	h.rotate()
	handler := h.admin("test")
	for _, tc := range []struct {
		secret string
		status int
	}{{"", 403}, {"test", 409}} {
		req := httptest.NewRequest(http.MethodPost, "/v1/trust-input", nil)
		req.Header.Set("X-Admin", tc.secret)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != tc.status || h.link.rememberInput {
			t.Error("input granted without a live session")
		}
	}
}
