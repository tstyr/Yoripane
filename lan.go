package main

import (
	"errors"
	"net"
	"net/http"
	"strconv"
)

// Easy LAN mode serves the receiver itself over plain HTTP so that a beginner
// needs neither a hosted site nor a certificate. The installer explains that it
// is for a trusted home network. Only directly attached private networks may
// connect, the pairing code works once and input still starts disabled.
const (
	lanSite = "lan"
	noLAN   = "Wi-Fi または有線 LAN への接続を確認してください。"
)

// lanAddress prefers the adapter Windows uses for its default route, because
// virtual machine adapters also look like attached private networks.
func lanAddress() net.IP {
	nets := attached()
	// Connecting a UDP socket selects a route without sending a packet.
	if c, err := net.Dial("udp4", "192.0.2.1:9"); err == nil {
		defer c.Close()
		if ip := c.LocalAddr().(*net.UDPAddr).IP; nets.has(ip) {
			return ip
		}
	}
	if len(nets) > 0 {
		return nets[0].IP
	}
	return nil
}
func (nets networks) has(ip net.IP) bool {
	for _, n := range nets {
		if n.IP.Equal(ip) {
			return true
		}
	}
	return false
}
func (h *host) lanURL() string {
	if ip := lanAddress(); ip != nil {
		return "http://" + net.JoinHostPort(ip.String(), strconv.Itoa(h.port))
	}
	return ""
}
func arrival(r *http.Request) net.IP {
	if a, ok := r.Context().Value(http.LocalAddrContextKey).(*net.TCPAddr); ok {
		return a.IP
	}
	return nil
}

// lanGate checks both ends of the connection, then the Host and Origin headers
// against the address that was really used. This also stops DNS rebinding.
func (h *host) lanGate(nets func() networks, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		remote, _, _ := net.SplitHostPort(r.RemoteAddr)
		local := arrival(r)
		if local == nil || !nets().permits(local, net.ParseIP(remote)) {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		addr := net.JoinHostPort(local.String(), strconv.Itoa(h.port))
		protected(addr, "http://"+addr, next).ServeHTTP(w, r)
	})
}
func (h *host) listenLAN(stop func()) (*http.Server, error) {
	l, err := net.Listen("tcp4", net.JoinHostPort("0.0.0.0", strconv.Itoa(h.port)))
	if err != nil {
		return nil, errors.New("接続用のポート " + strconv.Itoa(h.port) + " を使えません。ほかの Yoripane が起動していないか確認してください。")
	}
	s := server(h.lanGate(attached, h.client()))
	go func() {
		if e := s.Serve(l); !errors.Is(e, http.ErrServerClosed) {
			stop()
		}
	}()
	return s, nil
}
