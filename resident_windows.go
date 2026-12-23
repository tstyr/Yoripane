package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

func runResident(o options, site, peer string, resident, noOpen, register bool, duration time.Duration) error {
	if !validReceiver(peer) {
		return errors.New("specify the tablet's IPv4 address with -peer")
	}
	if resident {
		m, err := windows.CreateMutex(nil, false, wide("Local\\YoripaneResident"))
		if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
			w := winCall("FindWindowW", uintptr(unsafe.Pointer(wide("YoripaneResident"))), 0)
			if w != 0 && !noOpen {
				winCall("PostMessageW", w, 0x8041, 0, 0x202)
			}
			return nil
		}
		if err != nil {
			return err
		}
		defer windows.CloseHandle(m)
	}
	dir := filepath.Join(os.Getenv("LOCALAPPDATA"), "Yoripane")
	if o.Demo {
		dir = filepath.Join(dir, "Demo")
	}
	l, err := newLink(site, peer, dir)
	if err != nil {
		return err
	}
	h := &host{opts: o, url: l.site, link: l}
	h.rotate()
	admin, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	aa := admin.Addr().String()
	origin := "http://" + aa
	secret := token()
	local := server(protected(aa, origin, h.admin(secret)))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if duration > 0 {
		time.AfterFunc(duration, stop)
	}
	panel := origin + "/#" + secret
	if resident {
		if duration != 0 || o.Demo {
			return errors.New("resident mode requires a regular session without a timer")
		}
		ack := make(chan error, 1)
		cmd := startupCommand("-site", l.site, "-peer", peer)
		if _, bin := installedDefaults(); bin != "" && peer == "auto" {
			cmd = startupCommand()
		}
		go tray(ctx, stop, panel, cmd, h, ack)
		if e := <-ack; e != nil {
			return e
		}
		if register {
			if err := startup(cmd, true); err != nil {
				return err
			}
		}
	}
	h.startLink(ctx)
	go func() {
		if e := local.Serve(admin); !errors.Is(e, http.ErrServerClosed) {
			log.Print(e)
			stop()
		}
	}()
	if !noOpen {
		openPanel(panel)
	} else if !resident {
		fmt.Println("Private console", panel)
	}
	<-ctx.Done()
	local.Close()
	h.disconnect()
	return nil
}
