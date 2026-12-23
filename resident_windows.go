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
	"strconv"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

func runResident(o options, site, peer string, port int, resident, noOpen, register bool, duration time.Duration) error {
	lan := site == lanSite
	if !lan && !validReceiver(peer) {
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
	h := &host{opts: o, lan: lan, port: port}
	if !lan {
		l, err := newLink(site, peer, dir)
		if err != nil {
			return err
		}
		h.link, h.url = l, l.site
	}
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
	if lan {
		public, err := h.listenLAN(stop)
		if err != nil {
			return err
		}
		defer public.Close()
	}
	panel := origin + "/#" + secret
	if resident {
		if duration != 0 || o.Demo {
			return errors.New("resident mode requires a regular session without a timer")
		}
		ack := make(chan error, 1)
		args := []string{"-site", h.url, "-peer", peer}
		if lan {
			args = []string{"-lan", "-port", strconv.Itoa(port)}
		}
		if _, bin := installedDefaults(); bin != "" && (lan || peer == "auto") {
			args = nil
		}
		cmd := startupCommand(args...)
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
	if h.link != nil {
		h.startLink(ctx)
	}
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
		if lan {
			fmt.Println("Receiver", h.lanURL())
		}
	}
	<-ctx.Done()
	local.Close()
	h.disconnect()
	return nil
}
