package main

import (
	"encoding/binary"
	"errors"
	"github.com/pion/webrtc/v4/pkg/media"
	"io"
	"time"
)

var badFrame = errors.New("bad AVC frame")
var startCode = []byte{0, 0, 0, 1}

func avcHeaders(b []byte) ([]byte, error) {
	if len(b) < 7 || b[0] != 1 || b[4]&3 != 3 {
		return nil, badFrame
	}
	var out []byte
	b = b[5:]
	for _, mask := range []byte{31, 255} {
		if len(b) == 0 {
			return nil, badFrame
		}
		n := b[0] & mask
		b = b[1:]
		if n == 0 {
			return nil, badFrame
		}
		for range n {
			if len(b) < 2 {
				return nil, badFrame
			}
			size := int(binary.BigEndian.Uint16(b))
			b = b[2:]
			if size == 0 || size > len(b) {
				return nil, badFrame
			}
			out = append(out, startCode...)
			out = append(out, b[:size]...)
			b = b[size:]
		}
	}
	return out, nil
}
func annexB(b []byte) error {
	for len(b) > 0 {
		if len(b) < 4 {
			return badFrame
		}
		n := int(binary.BigEndian.Uint32(b))
		if n == 0 || n > len(b)-4 {
			return badFrame
		}
		copy(b, startCode)
		b = b[n+4:]
	}
	return nil
}

// FLV is only a length-delimited pipe between processes. A still desktop can
// stop producing frames, so never wait for the next picture to send this one.
func readFrames(r io.Reader, fps int, send func(media.Sample) error) error {
	var header [13]byte
	if _, e := io.ReadFull(r, header[:]); e != nil {
		return e
	}
	if string(header[:3]) != "FLV" || binary.BigEndian.Uint32(header[5:9]) != 9 {
		return badFrame
	}
	var params []byte
	for {
		var tag [11]byte
		if _, e := io.ReadFull(r, tag[:]); e != nil {
			return e
		}
		size := int(binary.BigEndian.Uint32(tag[:4]) & 0xffffff)
		data := make([]byte, size+4)
		if _, e := io.ReadFull(r, data); e != nil {
			return e
		}
		if int(binary.BigEndian.Uint32(data[size:])) != size+11 {
			return badFrame
		}
		if tag[0] != 9 {
			continue
		}
		if size < 5 || data[0]&15 != 7 {
			return badFrame
		}
		b := data[5:size]
		switch data[1] {
		case 0:
			var e error
			params, e = avcHeaders(b)
			if e != nil {
				return e
			}
		case 1:
			if len(params) == 0 || len(b) == 0 {
				return badFrame
			}
			if err := annexB(b); err != nil {
				return err
			}
			if data[0]>>4 == 1 {
				b = append(append([]byte{}, params...), b...)
			}
			if err := send(media.Sample{Data: b, Duration: time.Second / time.Duration(fps)}); err != nil {
				return err
			}
		case 2:
			return io.EOF
		default:
			return badFrame
		}
	}
}
