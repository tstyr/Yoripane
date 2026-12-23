package main

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"github.com/pion/webrtc/v4"
	"golang.org/x/net/websocket"
	"golang.org/x/sys/windows"
)

type link struct {
	site, peer, file         string
	secret                   []byte
	connected, rememberInput bool
	cancel                   context.CancelFunc
	ctx                      context.Context
}

func (l *link) code() string {
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(l.secret)
}
func (l *link) endpoint() string {
	id := sha256.Sum256(l.secret)
	return "wss://" + strings.TrimPrefix(l.site, "https://") + "/ws/" + hex.EncodeToString(id[:]) + "/host"
}
func protect(data []byte, save bool) ([]byte, error) {
	if len(data) == 0 || len(data) > 16384 {
		return nil, errors.New("invalid pairing file")
	}
	in := windows.DataBlob{Size: uint32(len(data)), Data: &data[0]}
	var out windows.DataBlob
	var e error
	if save {
		e = windows.CryptProtectData(&in, nil, nil, 0, nil, 1, &out)
	} else {
		e = windows.CryptUnprotectData(&in, nil, nil, 0, nil, 1, &out)
	}
	if e != nil {
		return nil, e
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	return append([]byte{}, unsafe.Slice(out.Data, out.Size)...), nil
}
func newLink(site, peer, dir string) (*link, error) {
	site = strings.TrimSuffix(site, "/")
	u, e := url.Parse(site)
	if e != nil || u.Scheme != "https" || u.User != nil || u.Host == "" || u.Host != u.Hostname() || site != "https://"+u.Host || !validReceiver(peer) {
		return nil, errors.New("use -site https://your-host and -peer with the receiver's private IPv4")
	}
	if e = os.MkdirAll(dir, 0700); e != nil {
		return nil, e
	}
	id := sha256.Sum256([]byte(site + "/" + peer))
	l := &link{site: site, peer: peer, file: filepath.Join(dir, fmt.Sprintf("pair-%x.bin", id[:8]))}
	data, e := os.ReadFile(l.file)
	if os.IsNotExist(e) {
		e = l.rotate()
	} else if e == nil {
		l.secret, e = protect(data, false)
		if len(l.secret) == 17 && l.secret[16] == 1 {
			l.secret = l.secret[:16:16]
			l.rememberInput = true
		}
	}
	if e != nil || len(l.secret) != 16 {
		return nil, errors.New("cannot read or create the user pairing file")
	}
	return l, nil
}
func (l *link) rotate() error {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return l.store(b, false)
}
func (l *link) store(b []byte, input bool) error {
	data := append([]byte(nil), b...)
	if input {
		data = append(data, 1)
	}
	data, e := protect(data, true)
	if e != nil {
		return e
	}
	if e = os.WriteFile(l.file+".tmp", data, 0600); e != nil {
		return e
	}
	if e = os.Rename(l.file+".tmp", l.file); e != nil {
		return e
	}
	l.secret = b
	l.rememberInput = input
	return nil
}
func seal(secret []byte, label string, plain []byte) (string, error) {
	block, e := aes.NewCipher(secret)
	if e != nil {
		return "", e
	}
	box, e := cipher.NewGCM(block)
	if e != nil {
		return "", e
	}
	nonce := make([]byte, box.NonceSize())
	_, _ = rand.Read(nonce)
	return base64.RawURLEncoding.EncodeToString(box.Seal(nonce, nonce, plain, []byte(label))), nil
}
func unseal(secret []byte, label, msg string) ([]byte, error) {
	block, e := aes.NewCipher(secret)
	if e != nil {
		return nil, e
	}
	box, e := cipher.NewGCM(block)
	if e != nil {
		return nil, e
	}
	b, e := base64.RawURLEncoding.DecodeString(msg)
	if e != nil || len(b) < box.NonceSize()+box.Overhead() {
		return nil, errors.New("invalid envelope")
	}
	return box.Open(nil, b[:box.NonceSize()], b[box.NonceSize():], []byte(label))
}
func routeFor(peer string) (net.IP, error) {
	peerIP := net.ParseIP(peer)
	if !localIP(peerIP) {
		return nil, errors.New("invalid private peer")
	}
	conn, e := net.DialUDP("udp4", nil, &net.UDPAddr{IP: peerIP, Port: 48200})
	if e != nil {
		return nil, e
	}
	defer conn.Close()
	ip := conn.LocalAddr().(*net.UDPAddr).IP
	addrs, e := net.InterfaceAddrs()
	if e != nil {
		return nil, e
	}
	for _, a := range addrs {
		if subnet, ok := a.(*net.IPNet); ok && ip.Equal(subnet.IP) && localIP(ip) && subnet.Contains(peerIP) {
			return ip, nil
		}
	}
	return nil, errors.New("receiver is not on an attached private subnet")
}
func (h *host) startLink(ctx context.Context) {
	l := h.link
	l.ctx = ctx
	var worker context.Context
	worker, l.cancel = context.WithCancel(ctx)
	site, endpoint, key := l.site, l.endpoint(), l.secret
	go func() {
		for worker.Err() == nil {
			h.listenLink(worker, site, endpoint, key)
			h.mu.Lock()
			if worker.Err() == nil {
				l.connected = false
			}
			h.mu.Unlock()
			select {
			case <-worker.Done():
				return
			case <-time.After(5 * time.Second):
			}
		}
	}()
}
func (h *host) listenLink(ctx context.Context, site, endpoint string, key []byte) {
	config, e := websocket.NewConfig(endpoint, site)
	if e != nil {
		return
	}
	dial, cancel := context.WithTimeout(ctx, 10*time.Second)
	ws, e := config.DialContext(dial)
	cancel()
	if e != nil {
		return
	}
	ws.MaxPayloadBytes = 48000
	defer ws.Close()
	done := make(chan struct{})
	defer close(done)
	send := func(data string) error {
		_ = ws.SetWriteDeadline(time.Now().Add(6 * time.Second))
		return websocket.Message.Send(ws, data)
	}
	go func() {
		tick := time.NewTicker(35 * time.Second)
		defer tick.Stop()
		for {
			select {
			case <-done:
				return
			case <-ctx.Done():
				ws.Close()
				return
			case <-tick.C:
				if send("ping") != nil {
					ws.Close()
					return
				}
			}
		}
	}()
	h.mu.Lock()
	if ctx.Err() == nil {
		h.link.connected = true
	}
	h.mu.Unlock()
	var challenge string
	var deadline time.Time
	for ctx.Err() == nil {
		var msg string
		_ = ws.SetReadDeadline(time.Now().Add(85 * time.Second))
		if websocket.Message.Receive(ws, &msg) != nil {
			return
		}
		if msg == "pong" {
			continue
		}
		if msg == "?" {
			challenge = token()
			deadline = time.Now().Add(12 * time.Second)
			if send(challenge) != nil {
				return
			}
			continue
		}
		if challenge == "" || time.Now().After(deadline) {
			continue
		}
		nonce := challenge
		challenge = ""
		raw, e := unseal(key, "offer/"+nonce, msg)
		if e != nil {
			continue
		}
		var req struct {
			Offer  webrtc.SessionDescription
			Ticket string
		}
		if json.Unmarshal(raw, &req) != nil {
			continue
		}
		answer, ticket, e := h.acceptLink(ctx, key, req.Offer, req.Ticket)
		if e != nil {
			continue
		}
		plain, _ := json.Marshal(map[string]any{"answer": answer, "ticket": ticket, "nativeTouch": !h.opts.MouseTouch, "diagnostics": h.opts.Diagnostics})
		sealed, e := seal(key, "answer/"+nonce, plain)
		if e != nil || send(sealed) != nil {
			return
		}
	}
}
func (h *host) acceptLink(ctx context.Context, key []byte, offer webrtc.SessionDescription, ticket string) (webrtc.SessionDescription, string, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	l := h.link
	if ctx.Err() != nil || !equal(string(key), string(l.secret)) {
		return webrtc.SessionDescription{}, "", errors.New("pairing revoked")
	}
	var ip net.IP
	var e error
	if l.peer != "auto" {
		ip, e = routeFor(l.peer)
	}
	if e != nil {
		h.problem = e.Error()
		return webrtc.SessionDescription{}, "", e
	}
	if h.ticket == "" {
		if ticket != "" {
			return webrtc.SessionDescription{}, "", errors.New("session expired")
		}
		if time.Now().After(h.expiry) {
			h.rotate()
		}
		ticket = h.code
	} else if h.active == nil && ticket == "" {
		ticket = h.ticket
	}
	return h.connectLocked(ticket, l.peer, ip, offer)
}
