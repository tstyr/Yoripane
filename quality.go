package main

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/pion/webrtc/v4/pkg/media"
)

type quality struct {
	Width int `json:"width"`
	FPS   int `json:"fps"`
	Mbps  int `json:"mbps"`
}

func (q quality) valid() bool {
	return (q.Width == 0 || q.Width >= 640 && q.Width <= 7680 && q.Width%2 == 0) && q.FPS >= 15 && q.FPS <= 60 && q.Mbps >= 2 && q.Mbps <= 50
}
func (o options) quality() quality { return quality{o.Width, o.FPS, o.Mbps} }

func (c *connection) reportVideo(s screen, status string) {
	o := c.video
	w, h := o.size(s)
	b, _ := json.Marshal(struct {
		quality
		Status string `json:"status"`
		W, H   int32
	}{o.quality(), status, w, h})
	if dc := c.control.Load(); dc != nil {
		_ = dc.SendText("video:" + string(b))
	}
}

// Restart only the capture child. Keep the display lease, input state, and RTP clock.
func (h *host) streamVideo(c *connection, s screen, o options, send func(media.Sample) error) error {
	status := "ready"

	for c.ctx.Err() == nil {
		ctx, cancel := context.WithCancel(c.ctx)
		done := make(chan error, 1)
		started := false
		go func(candidate options, response string) {
			done <- candidate.stream(ctx, s, send, func(enc string) {
				h.mu.Lock()
				c.encoder = enc
				c.video = candidate
				h.mu.Unlock()
				started = true
				c.changing.Store(false)
				c.reportVideo(s, response)
			})
		}(o, status)
		select {
		case err := <-done:
			cancel()
			if !started && status == "applied" && c.ctx.Err() == nil {
				o = c.video
				status = "restored"
				continue
			}
			return err
		case <-c.ctx.Done():
			cancel()
			<-done
			return c.ctx.Err()
		case q := <-c.changes:
			cancel()
			<-done
			if !started {
				return errors.New("capture stopped during update")
			}
			o = c.video
			o.Width, o.FPS, o.Mbps = q.Width, q.FPS, q.Mbps
			status = "applied"
		}
	}
	return c.ctx.Err()
}
