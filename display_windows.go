package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"golang.org/x/sys/windows"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

var user = windows.NewLazySystemDLL("user32.dll")
var bufferSizes = user.NewProc("GetDisplayConfigBufferSizes")
var query = user.NewProc("QueryDisplayConfig")
var apply = user.NewProc("SetDisplayConfig")
var info = user.NewProc("DisplayConfigGetDeviceInfo")

type endpoint struct {
	Adapter [2]uint32
	ID      uint32
}
type path struct {
	Source                                                                                   endpoint
	SourceMode, SourceFlags                                                                  uint32
	Target                                                                                   endpoint
	TargetMode, Technology, Rotation, Scaling, Num, Den, Scan, Available, TargetFlags, Flags uint32
}
type mode struct {
	Kind, ID uint32
	Adapter  [2]uint32
	Data     [12]uint32
}
type config struct {
	Paths []path
	Modes []mode
}
type header struct {
	Kind, Size uint32
	Which      endpoint
}
type targetName struct {
	Header                header
	Flags, Tech           uint32
	Manufacturer, Product uint16
	Connector             uint32
	Friendly              [64]uint16
	Device                [128]uint16
}
type sourceName struct {
	Header header
	Name   [32]uint16
}
type screen struct {
	Handle     uintptr
	X, Y, W, H int32
	Name       string
}

func topology(flags uintptr) (config, error) {
	for range 4 {
		var n, m uint32
		if r, _, _ := bufferSizes.Call(flags, uintptr(unsafe.Pointer(&n)), uintptr(unsafe.Pointer(&m))); r != 0 {
			return config{}, syscall.Errno(r)
		}
		if n == 0 || m == 0 {
			return config{}, errors.New("no display configuration")
		}
		c := config{make([]path, n), make([]mode, m)}
		r, _, _ := query.Call(flags, uintptr(unsafe.Pointer(&n)), uintptr(unsafe.Pointer(&c.Paths[0])), uintptr(unsafe.Pointer(&m)), uintptr(unsafe.Pointer(&c.Modes[0])), 0)
		if r == 122 {
			continue
		}
		if r != 0 {
			return config{}, syscall.Errno(r)
		}
		return config{c.Paths[:n], c.Modes[:m]}, nil
	}
	return config{}, errors.New("unstable topology")
}
func (c config) set(flags uintptr) error {
	if len(c.Paths) == 0 || len(c.Modes) == 0 {
		return errors.New("empty topology")
	}
	r, _, _ := apply.Call(uintptr(len(c.Paths)), uintptr(unsafe.Pointer(&c.Paths[0])), uintptr(len(c.Modes)), uintptr(unsafe.Pointer(&c.Modes[0])), flags|0x20)
	if r != 0 {
		return fmt.Errorf("SetDisplayConfig %x: %w", flags, syscall.Errno(r))
	}
	return nil
}
func names(p path) (string, string) {
	a := targetName{}
	a.Header = header{2, uint32(unsafe.Sizeof(a)), p.Target}
	b := sourceName{}
	b.Header = header{1, uint32(unsafe.Sizeof(b)), p.Source}
	if r, _, _ := info.Call(uintptr(unsafe.Pointer(&a))); r != 0 {
		return "", ""
	}
	if r, _, _ := info.Call(uintptr(unsafe.Pointer(&b))); r != 0 {
		return "", ""
	}
	return windows.UTF16ToString(b.Name[:]), strings.ToUpper(windows.UTF16ToString(a.Device[:]))
}
func isMTT(id string) bool { return strings.HasPrefix(id, "\\\\?\\DISPLAY#MTT1337#") }
func (c config) find(t endpoint) (screen, error) {
	for _, p := range c.Paths {
		if p.Target != t || p.Flags&1 == 0 {
			continue
		}
		for _, o := range c.Paths {
			if o.Source == p.Source && o.Target != t && o.Flags&1 != 0 {
				return screen{}, errors.New("clone rejected")
			}
		}
		name, id := names(p)
		if !isMTT(id) || name == "" {
			break
		}
		return monitor(name)
	}
	return screen{}, errors.New("isolated MTT target unavailable")
}

type rect struct{ Left, Top, Right, Bottom int32 }
type monInfo struct {
	Size         uint32
	Bounds, Work rect
	Flags        uint32
	Device       [32]uint16
}
type lookup struct {
	name   string
	result screen
}

var getMon = user.NewProc("GetMonitorInfoW")
var enumMon = user.NewProc("EnumDisplayMonitors")
var monitorMu sync.Mutex
var current lookup
var callback = windows.NewCallback(func(h, dc, rc, data uintptr) uintptr {
	l := &current
	var i monInfo
	i.Size = uint32(unsafe.Sizeof(i))
	if ok, _, _ := getMon.Call(h, uintptr(unsafe.Pointer(&i))); ok != 0 && i.Flags&1 == 0 && windows.UTF16ToString(i.Device[:]) == l.name {
		b := i.Bounds
		l.result = screen{h, b.Left, b.Top, b.Right - b.Left, b.Bottom - b.Top, l.name}
	}
	return 1
})

func monitor(name string) (screen, error) {
	monitorMu.Lock()
	defer monitorMu.Unlock()
	current = lookup{name: name}
	l := &current
	enumMon.Call(0, 0, callback, 0)
	if l.result.Handle == 0 {
		return screen{}, errors.New("missing or primary monitor")
	}
	return l.result, nil
}
func list() error {
	c, e := topology(1)
	if e != nil {
		return e
	}
	for _, p := range c.Paths {
		if p.Available == 0 {
			continue
		}
		name, id := names(p)
		fmt.Printf("%s active=%v MTT=%v source=%d target=%d tech=%d\n", name, p.Flags&1 != 0, isMTT(id), p.Source.ID, p.Target.ID, p.Technology)
	}
	return nil
}
func choose(all, active config) (path, error) {
	var pick path
	for _, p := range all.Paths {
		if p.Available == 0 || p.Flags&1 != 0 {
			continue
		}
		_, id := names(p)
		if !isMTT(id) {
			continue
		}
		used := false
		for _, a := range active.Paths {
			if p.Target == a.Target {
				return path{}, errors.New("MTT display already in use")
			}
			if p.Source == a.Source {
				used = true
			}
		}
		if used {
			continue
		}
		if pick.Available != 0 && pick.Target != p.Target {
			return path{}, errors.New("multiple MTT targets")
		}
		pick = p
	}
	if pick.Available == 0 {
		return path{}, errors.New("need one disconnected MTT1337 monitor in Windows display settings")
	}
	pick.Flags = 1
	pick.SourceMode = ^uint32(0)
	pick.TargetMode = ^uint32(0)
	return pick, nil
}
func (c config) preserves(old config) bool {
	for _, a := range old.Paths {
		found := false
		for _, b := range c.Paths {
			if a.Source == b.Source && a.Target == b.Target && a.Rotation == b.Rotation && a.Num == b.Num && a.Den == b.Den && int(a.SourceMode) < len(old.Modes) && int(b.SourceMode) < len(c.Modes) {
				u, v := old.Modes[a.SourceMode], c.Modes[b.SourceMode]
				found = true
				for j := range 5 {
					if u.Data[j] != v.Data[j] {
						found = false
					}
				}
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// A separate process holds the original layout. EOF also occurs if the server crashes.
func guard(probe bool) error {
	old, e := topology(2)
	if e != nil {
		return e
	}
	all, e := topology(1)
	if e != nil {
		return e
	}
	p, e := choose(all, old)
	if e != nil {
		return e
	}
	next := config{append(append([]path{}, old.Paths...), p), append([]mode{}, old.Modes...)}
	if e = next.set(0x40 | 0x400); e != nil {
		return e
	}
	if e = next.set(0x80 | 0x400); e != nil {
		return e
	}
	defer func() {
		now, err := topology(2)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return
		}
		for i, a := range now.Paths {
			if a.Target != p.Target {
				continue
			}
			// Never roll back independent changes while a session is open.
			if len(now.Paths) == len(old.Paths)+1 && now.preserves(old) {
				err = old.set(0x80)
			} else {
				now.Paths = append(now.Paths[:i], now.Paths[i+1:]...)
				err = now.set(0x80)
			}
			if err != nil {
				fmt.Fprintln(os.Stderr, "Detach failed, disconnect MTT in Settings:", err)
			}
			return
		}
	}()
	var s screen
	for range 20 {
		time.Sleep(150 * time.Millisecond)
		c, err := topology(2)
		if err != nil {
			continue
		}
		if !c.preserves(old) {
			return errors.New("layout changed unexpectedly")
		}
		s, e = c.find(p.Target)
		if e == nil {
			break
		}
	}
	if s.Handle == 0 {
		return errors.New("extension did not become ready")
	}
	if err := json.NewEncoder(os.Stdout).Encode(s); err != nil {
		return err
	}
	if probe {
		return nil
	}
	done := make(chan struct{})
	go func() { _, _ = io.Copy(io.Discard, os.Stdin); close(done) }()
	tick := time.NewTicker(300 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-done:
			return nil
		case <-tick.C:
			c, err := topology(2)
			if err != nil {
				return err
			}
			check, err := c.find(p.Target)
			if err != nil || check != s {
				return errors.New("monitor changed")
			}
		}
	}
}

type lease struct {
	screen
	pipe io.WriteCloser
	done chan struct{}
}

func (l *lease) close() {
	if l.pipe != nil {
		l.pipe.Close()
		<-l.done
	}
}
func acquire() (lease, error) {
	exe, e := os.Executable()
	if e != nil {
		return lease{}, e
	}
	cmd := exec.Command(exe, "-guard")
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000}
	cmd.Stderr = os.Stderr
	input, e := cmd.StdinPipe()
	if e != nil {
		return lease{}, e
	}
	out, e := cmd.StdoutPipe()
	if e != nil {
		return lease{}, e
	}
	if e = cmd.Start(); e != nil {
		return lease{}, e
	}
	l := lease{pipe: input, done: make(chan struct{})}
	line, e := bufio.NewReader(out).ReadBytes('\n')
	if e == nil {
		e = json.Unmarshal(line, &l.screen)
	}
	go func() { cmd.Wait(); close(l.done) }()
	if e != nil {
		l.close()
		return lease{}, errors.New("monitor activation failed")
	}
	return l, nil
}
