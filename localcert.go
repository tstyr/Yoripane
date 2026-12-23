package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"fmt"
	"net"
	"os"
	"time"
)

// Only public DER is exported. The issuer signs one leaf and is never saved.
func temporary(ip net.IP, path string) (tls.Certificate, error) {
	var empty tls.Certificate
	signer, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return empty, err
	}
	leaf, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return empty, err
	}
	now := time.Now()
	root := &x509.Certificate{Subject: pkix.Name{CommonName: "Yoripane temporary issuer " + now.UTC().Format("20060102-150405")}, NotBefore: now.Add(-5 * time.Minute), NotAfter: now.Add(8 * time.Hour), IsCA: true, BasicConstraintsValid: true, MaxPathLenZero: true, KeyUsage: x509.KeyUsageCertSign}
	der, err := x509.CreateCertificate(rand.Reader, root, root, &signer.PublicKey, signer)
	if err != nil {
		return empty, err
	}
	root, err = x509.ParseCertificate(der)
	if err != nil {
		return empty, err
	}
	cert := &x509.Certificate{Subject: pkix.Name{CommonName: "Yoripane"}, IPAddresses: []net.IP{ip}, NotBefore: root.NotBefore, NotAfter: root.NotAfter, KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	signed, err := x509.CreateCertificate(rand.Reader, cert, root, &leaf.PublicKey, signer)
	if err != nil {
		return empty, err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return empty, err
	}
	_, err = f.Write(der)
	closeErr := f.Close()
	if err != nil {
		return empty, err
	}
	if closeErr != nil {
		return empty, closeErr
	}
	fmt.Printf("Public issuer SHA-256 %X\nExpires %s\n", sha256.Sum256(der), root.NotAfter.Local())
	return tls.Certificate{Certificate: [][]byte{signed, der}, PrivateKey: leaf}, nil
}
