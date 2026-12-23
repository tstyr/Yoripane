package main

import (
	"github.com/pion/rtp"
	payload "github.com/pion/rtp/codecs"
	"time"
)

// WGC emits frames on change. Using one fixed increment per picture lets
// the media clock drift away from the desktop during pauses and bursts.
type videoClock struct {
	start time.Time
	last  int64
	pack  rtp.Packetizer
}

func (v *videoClock) packets(now time.Time, data []byte) []*rtp.Packet {
	if v.pack == nil {
		v.pack = rtp.NewPacketizerWithOptions(1200, &payload.H264Payloader{}, rtp.NewRandomSequencer(), 90000)
		v.start = now
	} else {
		ticks := max(v.last+1, now.Sub(v.start).Microseconds()*9/100)
		v.pack.SkipSamples(uint32(ticks - v.last))
		v.last = ticks
	}
	return v.pack.Packetize(data, 0)
}
