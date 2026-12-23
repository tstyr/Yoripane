package main

import (
	"net"
	"os"
	"path/filepath"
	"testing"
)

func TestAutomaticLAN(t *testing.T) {
	n := networks{&net.IPNet{IP: net.ParseIP("192.168.50.10"), Mask: net.CIDRMask(24, 32)}}
	for _, tc := range []struct {
		local, peer string
		ok          bool
	}{
		{"192.168.50.10", "192.168.50.26", true},
		{"192.168.60.10", "192.168.50.26", false},
		{"192.168.50.10", "192.168.60.26", false},
		{"192.168.50.10", "127.0.0.1", false},
		{"192.168.50.10", "203.0.113.4", false},
		{"192.168.50.10", "::1", false},
	} {
		if n.permits(net.ParseIP(tc.local), net.ParseIP(tc.peer)) != tc.ok {
			t.Errorf("bad filter %v", tc)
		}
	}
	if !validReceiver("auto") || validReceiver("AUTO") || validReceiver("0.0.0.0") {
		t.Fatal("incorrect mode")
	}
}
func TestInstalledOrigin(t *testing.T) {
	dir := t.TempDir()
	if _, bin := defaultsIn(dir); bin != "" {
		t.Fatal("unconfigured folder")
	}
	if err := os.WriteFile(filepath.Join(dir, "receiver.txt"), []byte("https://example.org\r\n"), 0600); err != nil {
		t.Fatal(err)
	}
	site, bin := defaultsIn(dir)
	if site != "https://example.org" || filepath.Base(bin) != "bin" {
		t.Fatal("setup settings unreadable")
	}
}
