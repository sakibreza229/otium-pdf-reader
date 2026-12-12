// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestWriteKittyRGBSingleChunk(t *testing.T) {
	rgb := []byte{255, 0, 0, 0, 255, 0} // 2x1 pixels
	var buf bytes.Buffer
	if err := TransmitKittyRGB(&buf, 1, rgb, 2, 1); err != nil {
		t.Fatalf("TransmitKittyRGB failed: %v", err)
	}
	got := buf.String()
	wantPrefix := "\x1b_Ga=t,i=1,f=24,s=2,v=1,q=2,m=0;"
	if !strings.HasPrefix(got, wantPrefix) {
		t.Fatalf("got %q, want prefix %q", got, wantPrefix)
	}
	if !strings.HasSuffix(got, "\x1b\\") {
		t.Fatalf("missing ST terminator in %q", got)
	}
	payload := strings.TrimSuffix(strings.TrimPrefix(got, wantPrefix), "\x1b\\")
	dec, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		t.Fatalf("base64 decode failed: %v", err)
	}
	if !bytes.Equal(dec, rgb) {
		t.Fatalf("decoded %v, want %v", dec, rgb)
	}
}

func TestWriteKittyRGBMultiChunk(t *testing.T) {
	// 4000 bytes -> 5336 base64 chars -> 2 chunks (4096 + 1240).
	rgb := make([]byte, 4000)
	for i := range rgb {
		rgb[i] = byte(i * 7)
	}
	var buf bytes.Buffer
	if err := TransmitKittyRGB(&buf, 2, rgb, 40, 33); err != nil {
		t.Fatalf("TransmitKittyRGB failed: %v", err)
	}

	chunks := strings.Split(buf.String(), "\x1b\\")
	// Trailing empty element after final \x1b\\.
	if len(chunks) != 3 || chunks[2] != "" {
		t.Fatalf("expected 2 chunks + trailing empty, got %d parts", len(chunks))
	}
	if !strings.HasPrefix(chunks[0], "\x1b_Ga=t,i=2,f=24,s=40,v=33,q=2,m=1;") {
		t.Fatalf("bad first chunk header: %q", chunks[0][:40])
	}
	if !strings.HasPrefix(chunks[1], "\x1b_Gm=0;") {
		t.Fatalf("bad second chunk header: %q", chunks[1][:20])
	}

	p0 := strings.SplitN(chunks[0], ";", 2)[1]
	p1 := strings.SplitN(chunks[1], ";", 2)[1]
	if len(p0) != kittyChunkSize {
		t.Fatalf("first chunk payload len=%d, want %d", len(p0), kittyChunkSize)
	}
	dec, err := base64.StdEncoding.DecodeString(p0 + p1)
	if err != nil {
		t.Fatalf("base64 decode failed: %v", err)
	}
	if !bytes.Equal(dec, rgb) {
		t.Fatalf("round-trip mismatch")
	}
}

func TestExtractRGBCrop(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	img.SetRGBA(1, 2, color.RGBA{R: 10, G: 20, B: 30, A: 255})
	img.SetRGBA(2, 2, color.RGBA{R: 40, G: 50, B: 60, A: 255})

	rgb, w, h := ExtractRGBCrop(img, image.Rect(1, 2, 3, 3))
	if w != 2 || h != 1 {
		t.Fatalf("got %dx%d, want 2x1", w, h)
	}
	want := []byte{10, 20, 30, 40, 50, 60}
	if !bytes.Equal(rgb, want) {
		t.Fatalf("got %v, want %v", rgb, want)
	}
}

func TestInvertRGB(t *testing.T) {
	rgb := []byte{0, 100, 255}
	InvertRGB(rgb)
	want := []byte{255, 155, 0}
	if !bytes.Equal(rgb, want) {
		t.Fatalf("got %v, want %v", rgb, want)
	}
}

func TestExtractRGBACropAndWrite(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 2, 1))
	img.SetRGBA(0, 0, color.RGBA{R: 255, G: 255, B: 255, A: 255}) // white -> transparent
	img.SetRGBA(1, 0, color.RGBA{R: 10, G: 20, B: 30, A: 255})    // dark -> opaque

	rgba, w, h := ExtractRGBACrop(img, img.Bounds(), false)
	if w != 2 || h != 1 {
		t.Fatalf("got %dx%d, want 2x1", w, h)
	}
	want := []byte{0, 0, 0, 0, 10, 20, 30, 255}
	if !bytes.Equal(rgba, want) {
		t.Fatalf("normal: got %v, want %v", rgba, want)
	}

	rgbaInv, _, _ := ExtractRGBACrop(img, img.Bounds(), true)
	wantInv := []byte{0, 0, 0, 0, 245, 235, 225, 255}
	if !bytes.Equal(rgbaInv, wantInv) {
		t.Fatalf("inverted: got %v, want %v", rgbaInv, wantInv)
	}

	var buf bytes.Buffer
	if err := TransmitKittyRGBA(&buf, 1, rgba, w, h); err != nil {
		t.Fatalf("TransmitKittyRGBA failed: %v", err)
	}
	if !strings.HasPrefix(buf.String(), "\x1b_Ga=t,i=1,f=32,s=2,v=1,q=2,m=0;") {
		t.Fatalf("bad header: %q", buf.String())
	}

	buf.Reset()
	if err := PlaceKittyImage(&buf, 1, 10, 20, 100, 200); err != nil {
		t.Fatalf("PlaceKittyImage failed: %v", err)
	}
	wantPlace := "\x1b_Ga=p,i=1,p=1,x=10,y=20,w=100,h=200,q=2\x1b\\"
	if buf.String() != wantPlace {
		t.Fatalf("got %q, want %q", buf.String(), wantPlace)
	}
}

func TestExtractIndexedCrop(t *testing.T) {
	img := image.NewRGBA(image.Rect(3, 5, 8, 8))
	for y := 5; y < 8; y++ {
		for x := 3; x < 8; x++ {
			img.SetRGBA(x, y, color.RGBA{255, 255, 255, 255})
		}
	}
	img.SetRGBA(5, 6, color.RGBA{128, 128, 128, 255})
	img.SetRGBA(6, 6, color.RGBA{0, 0, 0, 255})
	img.SetRGBA(4, 7, color.RGBA{255, 0, 0, 255})
	sub := img.SubImage(image.Rect(4, 6, 8, 8)).(*image.RGBA)
	pix, w, h := ExtractIndexedCrop(sub, image.Rect(4, 6, 7, 9))
	want := []byte{249, 0, 249, 127, 249, 255, 249, 179, 249, 0, 249, 0}
	if w != 3 || h != 2 || !bytes.Equal(pix, want) {
		t.Fatalf("got %dx%d %v, want 3x2 %v", w, h, pix, want)
	}
	if pix, w, h := ExtractIndexedCrop(img, image.Rect(0, 0, 1, 1)); pix != nil || w != 0 || h != 0 {
		t.Fatalf("empty crop: got %dx%d %v", w, h, pix)
	}
	var buf bytes.Buffer
	if err := writeKittyPixels(&buf, 1, pix, w, h, 16); err != nil {
		t.Fatal(err)
	}
	prefix := "\x1b_Ga=t,i=1,f=16,s=3,v=2,q=2,m=0;"
	if !strings.HasPrefix(buf.String(), prefix) || !strings.HasSuffix(buf.String(), "\x1b\\") {
		t.Fatalf("bad indexed transmission: %q", buf.String())
	}
	payload := strings.TrimSuffix(strings.TrimPrefix(buf.String(), prefix), "\x1b\\")
	decoded, err := base64.StdEncoding.DecodeString(payload)
	if err != nil || !bytes.Equal(decoded, want) {
		t.Fatalf("decoded %v, error %v, want %v", decoded, err, want)
	}
}

func TestExtractDarkBackgroundTransparency(t *testing.T) {
	// 3x2 dark-background image: mostly black with one white and one mid-gray pixel.
	img := image.NewRGBA(image.Rect(0, 0, 3, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 3; x++ {
			img.SetRGBA(x, y, color.RGBA{0, 0, 0, 255})
		}
	}
	img.SetRGBA(1, 0, color.RGBA{255, 255, 255, 255})
	img.SetRGBA(2, 0, color.RGBA{128, 128, 128, 255})

	// Indexed mode (t): black bg -> alpha 0, white -> alpha 255, mid-gray -> (128-20)*255/235 = 117.
	pix, w, h := ExtractIndexedCrop(img, img.Bounds())
	wantIdx := []byte{
		249, 0, 249, 255, 249, 117,
		249, 0, 249, 0, 249, 0,
	}
	if w != 3 || h != 2 || !bytes.Equal(pix, wantIdx) {
		t.Fatalf("indexed dark bg: got %dx%d %v, want 3x2 %v", w, h, pix, wantIdx)
	}

	// Full-color RGBA mode (T): black bg -> transparent, white & gray -> opaque.
	rgba, w, h := ExtractRGBACrop(img, img.Bounds(), false)
	wantRGBA := []byte{
		0, 0, 0, 0, 255, 255, 255, 255, 128, 128, 128, 255,
		0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	}
	if w != 3 || h != 2 || !bytes.Equal(rgba, wantRGBA) {
		t.Fatalf("rgba dark bg: got %dx%d %v, want 3x2 %v", w, h, rgba, wantRGBA)
	}

	// Inverted RGBA mode (i + t): black bg stays transparent, white text inverts to black.
	rgbaInv, _, _ := ExtractRGBACrop(img, img.Bounds(), true)
	wantInv := []byte{
		0, 0, 0, 0, 0, 0, 0, 255, 127, 127, 127, 255,
		0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	}
	if !bytes.Equal(rgbaInv, wantInv) {
		t.Fatalf("rgba dark bg inverted: got %v, want %v", rgbaInv, wantInv)
	}
}
