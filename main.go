package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"github.com/pion/webrtc/v4"
	qr "github.com/skip2/go-qrcode"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strings"
	"time"
)

//go:embed web/*
var assets embed.FS

func protected(addr, origin string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hdr := w.Header()
		hdr.Set("Cache-Control", "no-store")
		hdr.Set("X-Content-Type-Options", "nosniff")
		hdr.Set("Content-Security-Policy", "default-src 'self'; connect-src 'self'; frame-ancestors 'none'; object-src 'none'; img-src 'self' data:; base-uri 'none'; form-action 'self'")
		hdr.Set("Referrer-Policy", "no-referrer")
		hdr.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		if r.Host != addr || (r.Method != "GET" && r.Header.Get("Origin") != origin) {
			http.Error(w, "Forbidden", 403)
			return
		}
		next.ServeHTTP(w, r)
	})
}
func serveFiles(m *http.ServeMux, lan bool, index string, scripts ...string) {
	m.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })
	files, _ := fs.Sub(assets, "web")
	m.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		b, _ := fs.ReadFile(files, index)
		if lan {
			b = bytes.Replace(b, []byte(`<html lang="en">`), []byte(`<html lang="ja" data-lan="yes">`), 1)
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(b)
	})
	for _, name := range scripts {
		m.HandleFunc("GET /"+name, func(w http.ResponseWriter, r *http.Request) { http.ServeFileFS(w, r, files, name) })
	}
}
func (h *host) client() http.Handler {
	m := http.NewServeMux()
	serveFiles(m, h.lan, "index.html", "client.js", "pair.js", "app.webmanifest", "sw.js", "icon-180.png", "icon-192.png", "icon-512.png", "style.css")
	m.HandleFunc("POST /v1/connect", func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Key   string
			Offer webrtc.SessionDescription
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536)).Decode(&request) != nil {
			http.Error(w, "Bad offer", 400)
			return
		}
		peer, _, _ := net.SplitHostPort(r.RemoteAddr)
		if !localIP(net.ParseIP(peer)) {
			http.Error(w, "Forbidden", 403)
			return
		}
		local := h.ip
		if h.lan {
			local = arrival(r)
		}
		answer, key, err := h.connect(request.Key, peer, local, request.Offer)
		if err != nil {
			http.Error(w, "Pairing unavailable", 403)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(h.reply(answer, key))
	})
	return m
}
func (h *host) admin(secret string) http.Handler {
	m := http.NewServeMux()
	serveFiles(m, false, "host.html", "host.js", "style.css")
	m.HandleFunc("POST /v1/{op}", func(w http.ResponseWriter, r *http.Request) {
		if !equal(secret, r.Header.Get("X-Admin")) {
			http.Error(w, "Forbidden", 403)
			return
		}
		switch r.PathValue("op") {
		case "forget":
			h.mu.Lock()
			if l := h.link; l != nil {
				if err := l.rotate(); err != nil {
					h.mu.Unlock()
					http.Error(w, "Cannot reset pairing", 500)
					return
				}
				l.cancel()
				l.connected = false
				h.reset()
				h.startLink(l.ctx)
			}
			h.mu.Unlock()
		case "stop":
			h.disconnect()
		case "trust-input", "clear-input":
			h.mu.Lock()
			l := h.link
			enabled := r.PathValue("op") == "trust-input"
			if h.opts.Demo || l == nil || (enabled && (h.active == nil || h.active.frames.Load() == 0)) {
				h.mu.Unlock()
				http.Error(w, "No permitted session", 409)
				return
			}
			if err := l.store(l.secret, enabled); err != nil {
				h.mu.Unlock()
				http.Error(w, "Cannot save input preference", 500)
				return
			}
			if h.active != nil {
				h.active.input.allow(enabled)
			}
			h.mu.Unlock()
		case "toggle":
			h.mu.Lock()
			if c := h.active; c != nil && !h.opts.Demo {
				c.input.allow(!c.input.enabled())
			}
			h.mu.Unlock()
		case "status":
		default:
			http.NotFound(w, r)
			return
		}
		s := h.status()
		var data string
		if s.Code != "" {
			png, _ := qr.Encode(s.URL+"/#"+s.Code, qr.Medium, 256)
			data = "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(struct {
			state
			QR string
		}{s, data})
	})
	return m
}
func localIP(ip net.IP) bool { return ip.To4() != nil && (ip.IsLoopback() || ip.IsPrivate()) }
func server(handler http.Handler) *http.Server {
	return &http.Server{Handler: handler, ReadHeaderTimeout: 4 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 25 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 8192, TLSConfig: &tls.Config{MinVersion: tls.VersionTLS12}}
}
func main() {
	user.NewProc("SetProcessDpiAwarenessContext").Call(^uintptr(3))
	var o options
	site := flag.String("site", "", "trusted HTTPS origin for a hosted receiver")
	register := flag.Bool("startup", false, "enable sign-in startup after entering resident mode")
	lan := flag.Bool("lan", false, "serve the receiver over HTTP to directly attached private networks, for a trusted home LAN")
	resident := flag.Bool("resident", false, "run a hosted receiver in the notification area")
	guardMode := flag.Bool("guard", false, "internal display guard")
	inspect := flag.Bool("list", false, "list display paths")
	probe := flag.Bool("probe-display", false, "briefly extend and restore a disconnected MTT display")
	address := flag.String("bind", "127.0.0.1", "loopback or private IPv4")
	port := flag.Int("port", 48199, "client port")
	cert := flag.String("cert", "", "trusted TLS certificate chain in PEM format")
	key := flag.String("key", "", "TLS key in PEM format")
	offerCA := flag.Bool("offer-ca", false, "offer ONLY the generated public certificate for 10 minutes on TCP 48198")
	duration := flag.Duration("duration", 0, "shut down after this duration")
	issuer := flag.String("temporary-ca", "", "write a new 8-hour public issuer (.cer) for a test session")
	only := flag.String("peer", "", "only serve this receiver IPv4")
	noOpen := flag.Bool("no-open", false, "skip opening the local console")
	flag.BoolVar(&o.Diagnostics, "diagnostics", false, "print local video timings, including receiver counters, to the console")
	flag.BoolVar(&o.MouseTouch, "mouse-touch", false, "use mouse emulation for fingers instead of Windows touch")
	flag.BoolVar(&o.Demo, "demo", false, "use a synthetic pattern, disable input")
	flag.IntVar(&o.Width, "max-width", 1280, "downscale capture to this even pixel width (0 keeps the native mode)")
	flag.IntVar(&o.FPS, "fps", 60, "maximum frame rate (15-60)")
	flag.IntVar(&o.Mbps, "mbps", 5, "H.264 target Mbps (2-50)")
	flag.StringVar(&o.Encoder, "encoder", "auto", "auto, h264_amf, h264_nvenc, h264_qsv or libx264")
	prepare := flag.Bool("prepare-new-display", false, "setup only: detach a newly installed virtual monitor")
	flag.Parse()
	if *prepare {
		if e := prepareNewDisplay(); e != nil {
			log.Fatal(e)
		}
		return
	}
	if origin, bin := installedDefaults(); bin != "" {
		os.Setenv("PATH", bin+";"+os.Getenv("PATH"))
		if len(os.Args) == 1 || (*resident && *site == "" && !*lan) {
			*resident = true
			if *lan = origin == lanSite; !*lan {
				if !strings.HasPrefix(origin, "https://") {
					fatal("接続方法の設定を読み取れません。セットアップをもう一度実行してください。")
				}
				*site = origin
				*only = "auto"
			}
		}
	}
	if runtime.GOARCH != "amd64" {
		log.Fatal("Windows x64 required")
	}
	if *guardMode || *probe || *inspect {
		var err error
		if *inspect {
			err = list()
		} else {
			err = guard(*probe)
		}
		if err != nil {
			log.Fatal(err)
		}
		return
	}
	ip := net.ParseIP(*address)
	if !localIP(ip) || ip.String() != *address || *port < 1 || *port > 65535 {
		log.Fatal("use a private IPv4 or loopback and valid port")
	}
	if !o.quality().valid() || (o.Encoder != "auto" && codecs[o.Encoder] == nil) {
		log.Fatal("invalid video options")
	}
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		fatal("映像の変換に使う FFmpeg が見つかりません。セットアップをもう一度実行してください。(FFmpeg missing from PATH)")
	}
	if *register && !*resident {
		log.Fatal("-startup requires -resident")
	}
	if *resident || *site != "" || *lan {
		if *lan {
			if *site != "" || *only != "" {
				log.Fatal("-lan cannot be combined with -site or -peer")
			}
			*site = lanSite
		}
		if !ip.IsLoopback() || *offerCA || *issuer != "" || *cert != "" || *key != "" {
			log.Fatal("hosted pairing cannot use LAN server flags")
		}
		if e := runResident(o, *site, *only, *port, *resident, *noOpen, *register, *duration); e != nil {
			fatal(e)
		}
		return
	}
	if *offerCA && *issuer == "" {
		log.Fatal("-offer-ca requires -temporary-ca")
	}
	scheme := "http://"
	if *only != "" && (!localIP(net.ParseIP(*only)) || net.ParseIP(*only).String() != *only) {
		log.Fatal("invalid peer")
	}
	var pair tls.Certificate
	var err error
	if *issuer != "" {
		if *cert != "" || *key != "" || *only == "" {
			log.Fatal("temporary TLS requires -peer and no other certificate flags")
		}
		pair, err = temporary(ip, *issuer)
		if err != nil {
			log.Fatal(err)
		}
		scheme = "https://"
	} else if !ip.IsLoopback() || *cert != "" || *key != "" {
		if *cert == "" || *key == "" {
			log.Fatal("LAN requires -cert and -key")
		}
		pair, err = tls.LoadX509KeyPair(*cert, *key)
		if err != nil {
			log.Fatal(err)
		}
		if err = pair.Leaf.VerifyHostname(*address); err != nil {
			log.Fatal(err)
		}
		scheme = "https://"
	}
	addr := fmt.Sprintf("%s:%d", ip, *port)
	h := &host{opts: o, ip: ip, url: scheme + addr}
	h.rotate()
	client, err := net.Listen("tcp4", addr)
	if err != nil {
		log.Fatal(err)
	}
	admin, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	aa := admin.Addr().String()
	origin := "http://" + aa
	secret := token()
	local := server(protected(aa, origin, h.admin(secret)))
	receiver := h.client()
	public := server(protected(addr, h.url, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		remote, _, _ := net.SplitHostPort(r.RemoteAddr)
		if !localIP(net.ParseIP(remote)) || (*only != "" && remote != *only) {
			http.Error(w, "Forbidden", 403)
			return
		}
		receiver.ServeHTTP(w, r)
	})))
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	if *duration > 0 {
		time.AfterFunc(*duration, cancel)
	}
	if *offerCA {
		der := pair.Certificate[1]
		pair.Certificate = pair.Certificate[:1]
		caAddr := net.JoinHostPort(*address, "48198")
		caServer := server(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			remote, _, _ := net.SplitHostPort(r.RemoteAddr)
			if r.Host != caAddr || r.Method != "GET" || r.URL.Path != "/yoripane.cer" || remote != *only {
				http.NotFound(w, r)
				return
			}
			log.Print("Public certificate requested by selected device")
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("Content-Type", "application/x-x509-ca-cert")
			w.Header().Set("Content-Disposition", "attachment; filename=yoripane.cer")
			_, _ = w.Write(der)
		}))
		caListener, e := net.Listen("tcp4", caAddr)
		if e != nil {
			log.Fatal(e)
		}
		defer caServer.Close()
		time.AfterFunc(10*time.Minute, func() { caServer.Close() })
		go func() { _ = caServer.Serve(caListener) }()
	}
	go func() {
		if e := local.Serve(admin); !errors.Is(e, http.ErrServerClosed) {
			log.Print(e)
			cancel()
		}
	}()
	go func() {
		var e error
		if scheme == "https://" {
			public.TLSConfig.Certificates = []tls.Certificate{pair}
			e = public.ServeTLS(client, "", "")
		} else {
			e = public.Serve(client)
		}
		if !errors.Is(e, http.ErrServerClosed) {
			log.Print(e)
			cancel()
		}
	}()
	url := origin + "/#" + secret
	if *noOpen || exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", url).Start() != nil {
		fmt.Println("Private console", url)
	}
	fmt.Println("Receiver", h.url, "· Ctrl+C to stop")
	<-ctx.Done()
	public.Close()
	local.Close()
	h.disconnect()
}
