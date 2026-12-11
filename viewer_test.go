// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"image"
	"image/color"
	"math"
	"testing"
	"time"
)

func TestClampZoom(t *testing.T) {
	a4 := image.Rect(0, 0, 595, 842)

	if z := ClampZoom(0.1, a4); z != minZoom {
		t.Fatalf("below min: got %v, want %v", z, minZoom)
	}
	// On A4 (595x842), 800% would be ~200MB RGBA, so ClampZoom must cap below 8.0
	// such that (595*z)*(842*z)*4 <= 64MB.
	zMax := ClampZoom(8.0, a4)
	if zMax >= 8.0 {
		t.Fatalf("expected A4 max zoom to be capped below 8.0, got %v", zMax)
	}
	pixels := float64(a4.Dx()) * zMax * float64(a4.Dy()) * zMax
	if pixels*4 > float64(maxBitmapBytes)+1024 {
		t.Fatalf("capped bitmap exceeds 64MB: %.0f bytes", pixels*4)
	}

	// Small page should allow full 800%.
	small := image.Rect(0, 0, 200, 200)
	if z := ClampZoom(10.0, small); z != maxZoom {
		t.Fatalf("small page: got %v, want %v", z, maxZoom)
	}
}

func TestFitZoom(t *testing.T) {
	page := image.Rect(0, 0, 600, 800)
	if z := FitPageZoom(page, 1200, 800); math.Abs(z-1.0) > 1e-6 {
		t.Fatalf("FitPageZoom got %v, want 1.0", z)
	}
	if z := FitWidthZoom(page, 1200); math.Abs(z-2.0) > 1e-6 {
		t.Fatalf("FitWidthZoom got %v, want 2.0", z)
	}
}

func TestClampPan(t *testing.T) {
	// Image smaller than viewport -> always (0, 0).
	x, y := ClampPan(50, -10, 400, 300, 800, 600)
	if x != 0 || y != 0 {
		t.Fatalf("smaller image: got (%d,%d), want (0,0)", x, y)
	}

	// Image larger than viewport -> clamped to [0, img-view].
	x, y = ClampPan(-20, 500, 1000, 900, 800, 600)
	if x != 0 || y != 300 {
		t.Fatalf("larger image: got (%d,%d), want (0,300)", x, y)
	}
}

func TestParseKeys(t *testing.T) {
	in := []byte("j\x1b[A\x1b[B\x1b[C\x1b[D\x1b[5~\x1b[6~q")
	evs := parseKeys(in)
	want := []keyCode{keyRune, keyUp, keyDown, keyRight, keyLeft, keyPageUp, keyPageDown, keyRune}
	if len(evs) != len(want) {
		t.Fatalf("got %d events, want %d", len(evs), len(want))
	}
	for i, w := range want {
		if evs[i].code != w {
			t.Fatalf("event %d: got %v, want %v", i, evs[i].code, w)
		}
	}
}

func TestCanEdgeTurn(t *testing.T) {
	cooldown := 220 * time.Millisecond
	t0 := time.Now()

	if !canEdgeTurn(time.Time{}, t0, cooldown) {
		t.Fatal("expected first edge turn to be allowed")
	}
	if canEdgeTurn(t0, t0.Add(50*time.Millisecond), cooldown) {
		t.Fatal("expected edge turn within cooldown to be blocked")
	}
	if canEdgeTurn(t0, t0.Add(219*time.Millisecond), cooldown) {
		t.Fatal("expected edge turn at 219ms to be blocked")
	}
	if !canEdgeTurn(t0, t0.Add(220*time.Millisecond), cooldown) {
		t.Fatal("expected edge turn at 220ms to be allowed")
	}
}

func TestDrainVerticalKeys(t *testing.T) {
	ch := make(chan keyEvent, 8)
	ch <- keyEvent{code: keyDown}
	ch <- keyEvent{code: keyRune, r: 'j'}
	ch <- keyEvent{code: keyRune, r: 'q'}
	ch <- keyEvent{code: keyUp}

	drainVerticalKeys(ch)
	if len(ch) != 1 {
		t.Fatalf("got %d remaining keys, want 1", len(ch))
	}
	ev := <-ch
	if ev.code != keyRune || ev.r != 'q' {
		t.Fatalf("got %+v, want 'q'", ev)
	}
}

func newWhiteRGBA(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i] = 255
		img.Pix[i+1] = 255
		img.Pix[i+2] = 255
		img.Pix[i+3] = 255
	}
	return img
}

func TestContentBBox(t *testing.T) {
	// All-white page -> full bounds.
	white := newWhiteRGBA(100, 80)
	if got := ContentBBox(white, 245, 5); got != white.Bounds() {
		t.Fatalf("all-white: got %v, want %v", got, white.Bounds())
	}

	// Centered content -> content rect + pad.
	centered := newWhiteRGBA(100, 80)
	for y := 30; y < 50; y++ {
		for x := 40; x < 60; x++ {
			centered.SetRGBA(x, y, color.RGBA{0, 0, 0, 255})
		}
	}
	want := image.Rect(35, 25, 65, 55)
	if got := ContentBBox(centered, 245, 5); got != want {
		t.Fatalf("centered: got %v, want %v", got, want)
	}

	// Content touching edge -> clamped to image bounds.
	edge := newWhiteRGBA(100, 80)
	edge.SetRGBA(0, 0, color.RGBA{10, 10, 10, 255})
	edge.SetRGBA(99, 79, color.RGBA{10, 10, 10, 255})
	if got := ContentBBox(edge, 245, 5); got != edge.Bounds() {
		t.Fatalf("edge: got %v, want %v", got, edge.Bounds())
	}
}

func TestPagePixelFormat(t *testing.T) {
	cases := []struct {
		name        string
		transparent bool
		colorMode   bool
		inverted    bool
		indexed     bool
		want        int
	}{
		{"opaque", false, false, false, true, 24},
		{"opaque inverted", false, false, true, true, 24},
		{"theme-aware", true, false, false, true, 16},
		{"legacy terminal", true, false, false, false, 32},
		{"manual inversion", true, false, true, true, 32},
		{"full color", true, true, false, true, 32},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			v := Viewer{
				term:              &Term{indexedGraphics: tc.indexed},
				transparent:       tc.transparent,
				colorTransparency: tc.colorMode,
				inverted:          tc.inverted,
			}
			if got := v.pagePixelFormat(); got != tc.want {
				t.Fatalf("got format %d, want %d", got, tc.want)
			}
		})
	}
}
