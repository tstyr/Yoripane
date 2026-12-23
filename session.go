package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/big"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/pion/ice/v4"
	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
)

const grace = 12 * time.Second

type state struct {
	Remote, Online, LAN                            bool
	Code, Peer, Phase, Encoder, Size, URL, Problem string
	Input, Demo, MouseTouch, RememberInput         bool
	FPS, Mbps                                      int
	Frames, Bytes                                  uint64
}
type host struct {
	link                             *link
	lan                              bool
	port                             int
	mu                               sync.Mutex
	opts                             options
	ip                               net.IP
	url, code, ticket, peer, problem string
	expiry                           time.Time
	lastAttempt                      time.Time
	stopping                         bool
	active                           *connection
	display                          *lease
	timer                            *time.Timer
}
type connection struct {
	pc            *webrtc.PeerConnection
	ctx           context.Context
	stop          context.CancelFunc
	done          chan struct{}
	quit          atomic.Bool
	beat          atomic.Int64
	frames, bytes atomic.Uint64
	input         controls
	encoder       string
	video         options
	control       atomic.Pointer[webrtc.DataChannel]
	changes       chan quality
	changing      atomic.Bool
}

func token() string          { var b [32]byte; _, _ = rand.Read(b[:]); return hex.EncodeToString(b[:]) }
func equal(a, b string) bool { return a != "" && subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1 }
func (h *host) rotate() {
	x, err := rand.Int(rand.Reader, big.NewInt(100000000))
	if err != nil {
		panic(err)
	}
	h.code = fmt.Sprintf("%08d", x)
	h.expiry = time.Now().Add(5 * time.Minute)
	h.ticket = ""
	h.peer = ""
}
func (h *host) status() state {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.ticket == "" && time.Now().After(h.expiry) {
		h.rotate()
	}
	s := state{Code: h.code, Peer: h.peer, Phase: "Ready", URL: h.url, Problem: h.problem, Demo: h.opts.Demo, MouseTouch: h.opts.MouseTouch, FPS: h.opts.FPS, Mbps: h.opts.Mbps}
	if h.lan {
		s.LAN = true
		if s.URL = h.lanURL(); s.URL == "" {
			s.Code = ""
			s.Problem = noLAN
		}
	}
	if h.link != nil {
		s.Remote = true
		s.Online = h.link.connected
		s.RememberInput = h.link.rememberInput
		s.Code = h.link.code()
	}
	if h.ticket != "" {
		s.Phase = "Reconnecting"
		s.Code = ""
	}
	if s.Peer == "auto" {
		s.Peer = "ペアリング済み端末"
	}
	if l := h.display; l != nil {
		w, hgt := h.opts.size(l.screen)
		s.Size = fmt.Sprintf("%d × %d", w, hgt)
	}
	if c := h.active; c != nil {
		s.Phase = "Connecting"
		s.Input = c.input.enabled()
		if msg := c.input.problem(); msg != "" {
			s.Problem = msg
		}
		s.Encoder = c.encoder
		if c.encoder != "" && h.display != nil {
			w, height := c.video.size(h.display.screen)
			s.Size = fmt.Sprintf("%d × %d", w, height)
			s.FPS, s.Mbps = c.video.FPS, c.video.Mbps
		}
		s.Frames = c.frames.Load()
		s.Bytes = c.bytes.Load()
		if s.Frames > 0 {
			s.Phase = "Live"
		}
	}
	return s
}
func (h *host) reset() {
	if h.timer != nil {
		h.timer.Stop()
		h.timer = nil
	}
	if h.stopping {
		return
	}
	if h.active != nil {
		c := h.active
		h.active = nil
		h.stopping = true
		c.stop()
		h.mu.Unlock()
		<-c.done
		h.mu.Lock()
		h.stopping = false
	}
	if h.display != nil {
		h.display.close()
		h.display = nil
	}
	h.rotate()
}
func (h *host) disconnect() { h.mu.Lock(); defer h.mu.Unlock(); h.reset() }

func (h *host) authorize(key, ip string) bool {
	now := time.Now()
	if h.ticket != "" {
		return equal(h.ticket, key) && h.peer == ip
	}
	if now.Sub(h.lastAttempt) < time.Second {
		return false
	}
	h.lastAttempt = now
	return now.Before(h.expiry) && equal(h.code, key)
}

// reply lists what this host understands. Older receivers ignore the additions.
func (h *host) reply(answer webrtc.SessionDescription, ticket string) map[string]any {
	return map[string]any{"answer": answer, "ticket": ticket, "nativeTouch": !h.opts.MouseTouch, "nativeKeys": true, "diagnostics": h.opts.Diagnostics}
}
func (h *host) connect(key, ip string, local net.IP, offer webrtc.SessionDescription) (webrtc.SessionDescription, string, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.connectLocked(key, ip, local, offer)
}
func (h *host) connectLocked(key, ip string, local net.IP, offer webrtc.SessionDescription) (webrtc.SessionDescription, string, error) {
	if h.stopping || !h.authorize(key, ip) || h.active != nil || offer.Type != webrtc.SDPTypeOffer {
		return webrtc.SessionDescription{}, "", errors.New("denied")
	}
	var se webrtc.SettingEngine
	se.SetNetworkTypes([]webrtc.NetworkType{webrtc.NetworkTypeUDP4})
	var subnet networks
	if ip == "auto" {
		subnet = attached()
		if len(subnet) == 0 {
			h.problem = noLAN
			return webrtc.SessionDescription{}, "", errors.New("no LAN interface")
		}
		se.SetIPFilter(func(a net.IP) bool {
			for _, n := range subnet {
				if n.IP.Equal(a) {
					return true
				}
			}
			return false
		})
		se.SetRemoteIPFilter(func(a net.IP) bool { return subnet.permits(nil, a) })
	} else {
		se.SetIncludeLoopbackCandidate(local.IsLoopback())
		se.SetIPFilter(func(a net.IP) bool { return a.Equal(local) })
		se.SetRemoteIPFilter(func(a net.IP) bool { return a.Equal(net.ParseIP(ip)) })
	}
	se.SetICEMulticastDNSMode(ice.MulticastDNSModeDisabled)
	se.SetLite(true)
	if err := se.SetEphemeralUDPPortRange(48200, 48209); err != nil {
		return webrtc.SessionDescription{}, "", err
	}
	pc, e := webrtc.NewAPI(webrtc.WithSettingEngine(se)).NewPeerConnection(webrtc.Configuration{})
	if e != nil {
		return webrtc.SessionDescription{}, "", e
	}
	success := false
	defer func() {
		if !success {
			pc.Close()
		}
	}()
	ctx, stop := context.WithCancel(context.Background())
	defer func() {
		if !success {
			stop()
		}
	}()
	c := &connection{changes: make(chan quality, 1), pc: pc, ctx: ctx, stop: stop, done: make(chan struct{})}
	c.changing.Store(true)
	opened := make(chan struct{}, 1)
	pc.OnConnectionStateChange(func(s webrtc.PeerConnectionState) {
		switch s {
		case webrtc.PeerConnectionStateFailed, webrtc.PeerConnectionStateDisconnected, webrtc.PeerConnectionStateClosed:
			stop()
		}
	})
	var lastReport atomic.Int64
	var lastChange atomic.Int64
	pc.OnDataChannel(func(dc *webrtc.DataChannel) {
		if dc.Label() != "control-v1" || !c.control.CompareAndSwap(nil, dc) {
			_ = dc.Close()
			return
		}
		if !h.opts.Demo {
			c.input.listen(func(m string) { _ = dc.SendText(m) })
		}
		dc.OnOpen(func() {
			if ip == "auto" {
				pair, err := pc.SCTP().Transport().ICETransport().GetSelectedCandidatePair()
				if err != nil || pair == nil || !subnet.permits(net.ParseIP(pair.Local.Address), net.ParseIP(pair.Remote.Address)) {
					c.quit.Store(true)
					stop()
					return
				}
			}
			c.beat.Store(time.Now().Unix())
			select {
			case opened <- struct{}{}:
			default:
			}
		})
		dc.OnClose(stop)
		dc.OnMessage(func(m webrtc.DataChannelMessage) {
			if !m.IsString || len(m.Data) > 512 || ctx.Err() != nil {
				return
			}
			if len(m.Data) >= 6 && string(m.Data[:6]) == "video:" {
				var q quality
				now := time.Now().UnixMilli()
				if json.Unmarshal(m.Data[6:], &q) != nil || !q.valid() || now-lastChange.Load() < 1000 || !c.changing.CompareAndSwap(false, true) {
					_ = dc.SendText("video:rejected")
					return
				}
				lastChange.Store(now)
				select {
				case c.changes <- q:
				case <-ctx.Done():
				}
				return
			}
			switch string(m.Data) {
			case "pulse":
				_ = dc.SendText("ack")
			case "ping":
				c.beat.Store(time.Now().Unix())
				_ = dc.SendText("pong")
			case "bye":
				c.quit.Store(true)
				stop()
			default:
				if h.opts.Diagnostics && len(m.Data) > 0 && m.Data[0] == '[' {
					now := time.Now().Unix()
					var stats []int
					if json.Unmarshal(m.Data, &stats) == nil && len(stats) == 5 && lastReport.Swap(now) != now {
						log.Printf("rx fps=%d buffer_ms=%d decode_ms=%d control_ms=%d lost_total=%d", stats[0], stats[1], stats[2], stats[3], stats[4])
					}
					return
				}
				c.input.handle(m.Data)
			}
		})
	})
	track, e := webrtc.NewTrackLocalStaticRTP(webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeH264, ClockRate: 90000, SDPFmtpLine: "level-asymmetry-allowed=1;packetization-mode=1;profile-level-id=42e01f"}, "screen", "yoripane")
	if e != nil {
		return webrtc.SessionDescription{}, "", e
	}
	sender, e := pc.AddTrack(track)
	if e != nil {
		return webrtc.SessionDescription{}, "", e
	}
	if e = pc.SetRemoteDescription(offer); e != nil {
		return webrtc.SessionDescription{}, "", e
	}
	answer, e := pc.CreateAnswer(nil)
	if e != nil {
		return webrtc.SessionDescription{}, "", e
	}
	ready := webrtc.GatheringCompletePromise(pc)
	if e = pc.SetLocalDescription(answer); e != nil {
		return webrtc.SessionDescription{}, "", e
	}
	select {
	case <-ready:
	case <-time.After(5 * time.Second):
		return webrtc.SessionDescription{}, "", errors.New("ICE timeout")
	}
	success = true
	if h.timer != nil {
		h.timer.Stop()
		h.timer = nil
	}
	h.problem = ""
	h.ticket = token()
	h.peer = ip
	h.active = c
	go func() {
		buf := make([]byte, 1500)
		for {
			if _, _, e := sender.Read(buf); e != nil {
				return
			}
		}
	}()
	go h.run(c, track, opened)
	return *pc.LocalDescription(), h.ticket, nil
}

// explain shows the reason on the tablet, where the person is looking.
func (c *connection) explain(problem string) {
	if dc := c.control.Load(); dc != nil && dc.SendText("problem:"+problem) == nil {
		time.Sleep(200 * time.Millisecond)
	}
}

func (h *host) finish(c *connection) {
	c.stop()
	c.input.allow(false)
	c.pc.Close()
	close(c.done)
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.active != c {
		return
	}
	h.active = nil
	if c.quit.Load() {
		h.reset()
		return
	}
	ticket := h.ticket
	h.timer = time.AfterFunc(grace, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		if h.active == nil && h.ticket == ticket {
			h.reset()
		}
	})
}
func (h *host) run(c *connection, track *webrtc.TrackLocalStaticRTP, opened <-chan struct{}) {
	defer h.finish(c)
	select {
	case <-opened:
	case <-c.ctx.Done():
		return
	case <-time.After(15 * time.Second):
		return
	}
	h.mu.Lock()
	if h.active != c || c.ctx.Err() != nil {
		h.mu.Unlock()
		return
	}
	if h.display == nil {
		l := lease{screen: screen{W: 1280, H: 720}}
		if !h.opts.Demo {
			var e error
			if l, e = acquire(); e != nil {
				h.problem = e.Error()
				if h.lan || (h.link != nil && h.link.peer == "auto") {
					h.problem = "仮想画面を使えません。Windows のディスプレイ設定で仮想画面だけを切断し、もう一度接続してください。"
				}
				problem := h.problem
				c.quit.Store(true)
				h.mu.Unlock()
				c.explain(problem)
				return
			}
		}
		h.display = &l
	}
	l := h.display
	c.input.setScreen(l.screen)
	c.input.allow(h.link != nil && h.link.rememberInput && !h.opts.Demo)
	o := h.opts
	h.mu.Unlock()
	go func() {
		t := time.NewTicker(time.Second)
		defer t.Stop()
		prev := time.Now()
		var last uint64
		for {
			select {
			case <-c.ctx.Done():
				return
			case <-l.done:
				c.quit.Store(true)
				c.stop()
				return
			case <-t.C:
				if h.opts.Diagnostics {
					now := time.Now()
					n := c.frames.Load()
					log.Printf("sent %.1f fps", float64(n-last)/now.Sub(prev).Seconds())
					prev = now
					last = n
				}
				if time.Now().Unix()-c.beat.Load() > 9 {
					c.stop()
					return
				}
			}
		}
	}()
	var clock videoClock
	err := h.streamVideo(c, l.screen, o, func(m media.Sample) error {
		if c.ctx.Err() != nil {
			return c.ctx.Err()
		}
		for _, packet := range clock.packets(time.Now(), m.Data) {
			if e := track.WriteRTP(packet); e != nil {
				return e
			}
		}
		c.frames.Add(1)
		c.bytes.Add(uint64(len(m.Data)))
		return nil
	})
	if c.ctx.Err() == nil {
		log.Printf("video stopped: %v", err)
		c.quit.Store(true)
		h.mu.Lock()
		h.problem = "映像の取り込みが止まりました。もう一度接続してください。続く場合は PC を再起動してください。"
		problem := h.problem
		h.mu.Unlock()
		c.explain(problem)
	}
}
