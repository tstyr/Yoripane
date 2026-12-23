package main

import "testing"

func TestQualityBounds(t *testing.T) {
	for _, q := range []quality{{0, 60, 50}, {640, 15, 2}, {1280, 60, 5}, {7680, 30, 20}} {
		if !q.valid() {
			t.Errorf("valid setting rejected: %v", q)
		}
	}
	for _, q := range []quality{{-1, 60, 5}, {1921, 30, 10}, {8000, 30, 5}, {1280, 14, 5}, {1280, 61, 5}, {0, 30, 1}, {0, 30, 51}, {}} {
		if q.valid() {
			t.Errorf("invalid setting accepted: %v", q)
		}
	}
}

func TestQualityStatus(t *testing.T) {
	h := host{opts: options{Width: 1280, FPS: 60, Mbps: 5}, display: &lease{screen: screen{W: 1920, H: 1080}}, active: &connection{video: options{Width: 960, FPS: 30, Mbps: 4}, encoder: "test"}}
	s := h.status()
	if s.Size != "960 × 540" || s.FPS != 30 || s.Mbps != 4 || h.opts.Width != 1280 {
		t.Fatal("current stream and defaults must be separate")
	}
}
