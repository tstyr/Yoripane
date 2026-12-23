package main

import (
	"crypto/x509"
	"net"
	"os"
	"path/filepath"
	"testing"
)

func TestLocalCert(t *testing.T) {
	file := filepath.Join(t.TempDir(), "public.cer")
	ip := net.ParseIP("192.168.1.30")
	pair, e := temporary(ip, file)
	if e != nil {
		t.Fatal(e)
	}
	d, e := os.ReadFile(file)
	if e != nil {
		t.Fatal(e)
	}
	root, e := x509.ParseCertificate(d)
	if e != nil {
		t.Fatal(e)
	}
	leaf, e := x509.ParseCertificate(pair.Certificate[0])
	if e != nil {
		t.Fatal(e)
	}
	pool := x509.NewCertPool()
	pool.AddCert(root)
	if _, e = leaf.Verify(x509.VerifyOptions{Roots: pool, DNSName: ip.String()}); e != nil {
		t.Fatal(e)
	}
	if leaf.VerifyHostname("192.168.1.31") == nil {
		t.Fatal("overbroad certificate")
	}
	if _, e = temporary(ip, file); e == nil {
		t.Fatal("overwrote existing file")
	}
}
