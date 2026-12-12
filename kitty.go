// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"bufio"
	"encoding/base64"
	"fmt"
	"image"
	"io"
)

const kittyChunkSize = 4096

// DeleteAllImages sends a=d,d=A to clear all Kitty images from the screen.
func DeleteAllImages(w io.Writer) error {
	_, err := io.WriteString(w, "\x1b_Ga=d,d=A,q=2\x1b\\")
	return err
}

// DeleteImageID deletes a specific Kitty image ID (a=d,d=i,i=<id>).
func DeleteImageID(w io.Writer, id int) error {
	if id <= 0 {
		return nil
	}
	_, err := fmt.Fprintf(w, "\x1b_Ga=d,d=i,i=%d,q=2\x1b\\", id)
	return err
}

// PlaceKittyImage places an already-transmitted image (a=p) with a source rectangle.
func PlaceKittyImage(w io.Writer, id, srcX, srcY, srcW, srcH int) error {
	_, err := fmt.Fprintf(w, "\x1b_Ga=p,i=%d,p=1,x=%d,y=%d,w=%d,h=%d,q=2\x1b\\",
		id, srcX, srcY, srcW, srcH)
	return err
}

// ExtractRGBCrop copies the crop rectangle from img into tightly packed RGB bytes (3 bytes/pixel).
func ExtractRGBCrop(img *image.RGBA, crop image.Rectangle) ([]byte, int, int) {
	r := crop.Intersect(img.Bounds())
	w, h := r.Dx(), r.Dy()
	if w <= 0 || h <= 0 {
		return nil, 0, 0
	}

	rgb := make([]byte, w*h*3)
	dst := 0
	for y := r.Min.Y; y < r.Max.Y; y++ {
		srcRow := img.PixOffset(r.Min.X, y)
		for x := 0; x < w; x++ {
			si := srcRow + x*4
			rgb[dst] = img.Pix[si]
			rgb[dst+1] = img.Pix[si+1]
			rgb[dst+2] = img.Pix[si+2]
			dst += 3
		}
	}
	return rgb, w, h
}

// InvertRGB inverts RGB bytes in-place (used on the visible crop only).
func InvertRGB(rgb []byte) {
	for i := range rgb {
		rgb[i] = 255 - rgb[i]
	}
}

// isDarkBackground samples up to a 16x16 grid across r and returns true
// when strictly more than half of the sampled pixels are dark (gray < 128).
func isDarkBackground(img *image.RGBA, r image.Rectangle) bool {
	w, h := r.Dx(), r.Dy()
	if w <= 0 || h <= 0 {
		return false
	}
	stepX := (w + 15) / 16
	stepY := (h + 15) / 16
	dark, total := 0, 0
	for y := r.Min.Y; y < r.Max.Y; y += stepY {
		row := img.PixOffset(r.Min.X, y)
		for x := 0; x < w; x += stepX {
			i := row + x*4
			gray := (299*int(img.Pix[i]) + 587*int(img.Pix[i+1]) + 114*int(img.Pix[i+2])) / 1000
			if gray < 128 {
				dark++
			}
			total++
		}
	}
	return dark > total/2
}

// ExtractRGBACrop extracts crop into RGBA bytes (4 bytes/pixel) with near-white
// (or near-black on dark-background pages) pixels made transparent.
// If invert is true, RGB channels are inverted.
func ExtractRGBACrop(img *image.RGBA, crop image.Rectangle, invert bool) ([]byte, int, int) {
	r := crop.Intersect(img.Bounds())
	w, h := r.Dx(), r.Dy()
	if w <= 0 || h <= 0 {
		return nil, 0, 0
	}

	darkBg := isDarkBackground(img, r)
	rgba := make([]byte, w*h*4)
	dst := 0
	for y := r.Min.Y; y < r.Max.Y; y++ {
		srcRow := img.PixOffset(r.Min.X, y)
		for x := 0; x < w; x++ {
			si := srcRow + x*4
			cr, cg, cb := img.Pix[si], img.Pix[si+1], img.Pix[si+2]

			var a uint8
			if darkBg {
				maxC := cr
				if cg > maxC {
					maxC = cg
				}
				if cb > maxC {
					maxC = cb
				}
				switch {
				case maxC <= 20:
					a = 0
				case maxC <= 60:
					a = uint8(int(maxC-20) * 255 / 40)
				default:
					a = 255
				}
			} else {
				minC := cr
				if cg < minC {
					minC = cg
				}
				if cb < minC {
					minC = cb
				}
				switch {
				case minC >= 245:
					a = 0
				case minC >= 200:
					a = uint8(int(245-minC) * 255 / 45)
				default:
					a = 255
				}
			}

			if invert {
				cr = 255 - cr
				cg = 255 - cg
				cb = 255 - cb
			}
			if a == 0 {
				cr, cg, cb = 0, 0, 0
			}
			rgba[dst] = cr
			rgba[dst+1] = cg
			rgba[dst+2] = cb
			rgba[dst+3] = a
			dst += 4
		}
	}
	return rgba, w, h
}

// ExtractIndexedCrop converts a page to a foreground-color alpha mask,
// automatically adapting to light-backed or dark-backed pages.
// Kitty resolves palette index 249 to its current default foreground.
func ExtractIndexedCrop(img *image.RGBA, crop image.Rectangle) ([]byte, int, int) {
	r := crop.Intersect(img.Bounds())
	w, h := r.Dx(), r.Dy()
	if w <= 0 || h <= 0 {
		return nil, 0, 0
	}

	darkBg := isDarkBackground(img, r)
	pixels := make([]byte, w*h*2)
	dst := 0
	for y := r.Min.Y; y < r.Max.Y; y++ {
		srcRow := img.PixOffset(r.Min.X, y)
		for x := 0; x < w; x++ {
			i := srcRow + x*4
			gray := (299*int(img.Pix[i]) + 587*int(img.Pix[i+1]) + 114*int(img.Pix[i+2])) / 1000
			var alpha uint8
			if darkBg {
				if gray > 20 {
					alpha = uint8((gray - 20) * 255 / 235)
				}
			} else {
				alpha = uint8(255 - gray)
			}
			pixels[dst] = 249
			pixels[dst+1] = alpha
			dst += 2
		}
	}
	return pixels, w, h
}

// TransmitKittyRGB stores raw RGB pixels under id using a=t,f=24 (without placing).
func TransmitKittyRGB(w io.Writer, id int, rgb []byte, width, height int) error {
	return writeKittyPixels(w, id, rgb, width, height, 24)
}

// TransmitKittyRGBA stores raw RGBA pixels under id using a=t,f=32 (without placing).
func TransmitKittyRGBA(w io.Writer, id int, rgba []byte, width, height int) error {
	return writeKittyPixels(w, id, rgba, width, height, 32)
}

func writeKittyPixels(w io.Writer, id int, pix []byte, width, height, format int) error {
	if width <= 0 || height <= 0 || len(pix) == 0 {
		return nil
	}

	encLen := base64.StdEncoding.EncodedLen(len(pix))
	b64 := make([]byte, encLen)
	base64.StdEncoding.Encode(b64, pix)

	bw := bufio.NewWriterSize(w, 16*1024)
	for offset := 0; offset < len(b64); offset += kittyChunkSize {
		end := offset + kittyChunkSize
		more := 1
		if end >= len(b64) {
			end = len(b64)
			more = 0
		}

		if offset == 0 {
			fmt.Fprintf(bw, "\x1b_Ga=t,i=%d,f=%d,s=%d,v=%d,q=2,m=%d;", id, format, width, height, more)
		} else {
			fmt.Fprintf(bw, "\x1b_Gm=%d;", more)
		}
		if _, err := bw.Write(b64[offset:end]); err != nil {
			return err
		}
		if _, err := bw.WriteString("\x1b\\"); err != nil {
			return err
		}
	}
	return bw.Flush()
}
