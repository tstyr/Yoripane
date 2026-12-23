package main

import (
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func validReceiver(peer string) bool {
	if peer == "auto" {
		return true
	}
	ip := net.ParseIP(peer)
	return localIP(ip) && ip.String() == peer
}

// In automatic mode, expose only directly connected RFC1918 candidates.
// The selected ICE pair is checked again before the display is leased.
type networks []*net.IPNet

func attached() networks {
	var nets networks
	adapters, _ := net.Interfaces()
	for _, a := range adapters {
		if a.Flags&net.FlagUp == 0 || a.Flags&net.FlagLoopback != 0 || a.Flags&net.FlagPointToPoint != 0 {
			continue
		}
		addresses, _ := a.Addrs()
		for _, addr := range addresses {
			if n, ok := addr.(*net.IPNet); ok && n.IP.To4() != nil && n.IP.IsPrivate() {
				ones, bits := n.Mask.Size()
				if bits == 32 && ones >= 8 && ones < 32 {
					nets = append(nets, n)
				}
			}
		}
	}
	return nets
}
func (nets networks) permits(local, remote net.IP) bool {
	if remote.To4() == nil || !remote.IsPrivate() {
		return false
	}
	for _, n := range nets {
		if (local == nil || n.IP.Equal(local)) && n.Contains(remote) {
			return true
		}
	}
	return false
}

func installedDefaults() (string, string) {
	exe, _ := os.Executable()
	return defaultsIn(filepath.Dir(exe))
}
func defaultsIn(dir string) (string, string) {
	data, err := os.ReadFile(filepath.Join(dir, "receiver.txt"))
	if err != nil {
		return "", ""
	}
	return strings.TrimSpace(strings.TrimPrefix(string(data), "\ufeff")), filepath.Join(dir, "tools", "ffmpeg-9.1-essentials_build", "bin")
}

// Setup calls this only immediately after creating a new virtual adapter.
func prepareNewDisplay() error {
	for range 30 {
		time.Sleep(500 * time.Millisecond)
		current, err := topology(2)
		if err != nil {
			continue
		}
		index := -1
		for i, p := range current.Paths {
			_, id := names(p)
			if isMTT(id) {
				if index >= 0 {
					return errors.New("multiple virtual monitors")
				}
				index = i
			}
		}
		if index < 0 {
			if all, e := topology(1); e == nil {
				if _, e = choose(all, current); e == nil {
					return nil
				}
			}
			continue
		}
		if len(current.Paths) < 2 {
			return errors.New("cannot disconnect the only display")
		}
		target := current.Paths[index]
		for i, p := range current.Paths {
			if i != index && p.Source == target.Source {
				return errors.New("mirror configuration requires manual setup")
			}
		}
		current.Paths = append(current.Paths[:index], current.Paths[index+1:]...)
		if err := current.set(0x40); err != nil {
			return err
		}
		return current.set(0x80 | 0x200)
	}
	return errors.New("no MTT monitor was detected")
}
