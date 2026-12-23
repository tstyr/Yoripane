package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"github.com/pion/webrtc/v4/pkg/media"

	"os"
	"os/exec"
	"strconv"
	"syscall"
	"time"
)

type options struct {
	FPS, Mbps, Width              int
	Encoder                       string
	Demo, MouseTouch, Diagnostics bool
}

var codecs = map[string][]string{
	"h264_amf":   {"-usage", "ultralowlatency", "-profile:v", "constrained_baseline", "-quality", "speed", "-async_depth", "1", "-latency", "1", "-forced_idr", "1"},
	"h264_nvenc": {"-tune", "ull", "-profile:v", "baseline", "-preset", "p2", "-zerolatency", "1"},
	"h264_qsv":   {"-profile:v", "baseline", "-async_depth", "1", "-look_ahead", "0"},
	"libx264":    {"-profile:v", "baseline", "-preset", "ultrafast", "-tune", "zerolatency"},
}

func (o options) size(s screen) (int32, int32) {
	if o.Width == 0 || s.W <= int32(o.Width) {
		return s.W, s.H
	}
	w := int32(o.Width)
	return w, max(2, ((s.H*w+s.W)/(2*s.W))*2)
}
func (o options) args(s screen, probe bool) []string {
	fps := strconv.Itoa(o.FPS)
	w, h := o.size(s)
	rate := strconv.Itoa(o.Mbps) + "M"
	a := []string{"-hide_banner", "-loglevel", "error", "-nostdin"}
	if probe || o.Demo {
		if !probe {
			a = append(a, "-re", "-readrate_initial_burst", "0", "-readrate_catchup", "1")
		}
		a = append(a, "-f", "lavfi", "-i", fmt.Sprintf("testsrc2=size=%dx%d:rate=%d", w, h, o.FPS), "-vf", "format=nv12")
	} else {
		f := fmt.Sprintf("gfxcapture=hmonitor=%d:max_framerate=%s:capture_cursor=1", s.Handle, fps)
		if w != s.W {
			f += fmt.Sprintf(":width=%d:height=%d:resize_mode=scale", w, h)
		}
		f += ",hwdownload,format=bgra,format=nv12"
		a = append(a, "-filter_complex_threads", "3", "-filter_complex", f)
	}
	a = append(a, "-an", "-c:v", o.Encoder)
	a = append(a, codecs[o.Encoder]...)
	a = append(a, "-force_key_frames", "expr:gte(t,prev_forced_t+1)+isnan(prev_forced_t)", "-g", fps, "-bf", "0", "-b:v", rate, "-maxrate", rate, "-bufsize", strconv.Itoa(o.Mbps*100)+"k", "-fps_mode", "passthrough", "-bsf:v", "h264_metadata=aud=insert")
	if probe {
		return append(a, "-frames:v", "3", "-f", "h264", "pipe:1")
	}
	return append(a, "-flush_packets", "1", "-flvflags", "no_duration_filesize", "-f", "flv", "pipe:1")
}
func (o options) candidates() []string {
	if o.Encoder != "auto" {
		return []string{o.Encoder}
	}
	return []string{"h264_amf", "h264_nvenc", "h264_qsv", "libx264"}
}
func (o options) probe(ctx context.Context, s screen) bool {
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "ffmpeg", o.args(s, true)...)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000}
	b, e := cmd.Output()
	return e == nil && bytes.Contains(b, aud)
}

var aud = []byte{0, 0, 1, 9}

func (o options) stream(ctx context.Context, s screen, send func(media.Sample) error, using func(string)) error {
	if !o.Demo && s.Handle == 0 {
		return errors.New("missing monitor handle")
	}
	for _, enc := range o.candidates() {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		o.Encoder = enc
		if !o.probe(ctx, s) {
			continue
		}
		if !o.Demo {
			if current, err := monitor(s.Name); err != nil || current != s {
				return errors.New("display changed")
			}
		}
		child, stop := context.WithCancel(ctx)
		cmd := exec.CommandContext(child, "ffmpeg", o.args(s, false)...)
		cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000}
		cmd.Stderr = os.Stderr
		out, e := cmd.StdoutPipe()
		if e != nil {
			stop()
			return e
		}
		if e = cmd.Start(); e != nil {
			stop()
			return e
		}
		timer := time.AfterFunc(4*time.Second, stop)
		started := false
		e = readFrames(out, o.FPS, func(sample media.Sample) error {
			if !started {
				timer.Stop()
				using(enc)
				started = true
			}
			return send(sample)
		})
		timer.Stop()
		stop()
		_ = cmd.Wait()
		if started {
			return e
		}
	}
	return errors.New("no working capture and H.264 encoder combination")
}
