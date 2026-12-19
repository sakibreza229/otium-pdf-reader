// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	"image/gif"
	"os"
	"time"
)

//go:embed assets/oneko.gif
var onekoGIF []byte

const (
	petTileSize    = 32
	petBaseID      = 10
	petFramePeriod = 500 * time.Millisecond
)

// loadOnekoSleepFrames decodes the embedded oneko sprite sheet and returns the
// two 32x32 sleeping frames as tightly packed RGBA byte slices.
func loadOnekoSleepFrames() ([2][]byte, error) {
	var frames [2][]byte
	img, err := gif.Decode(bytes.NewReader(onekoGIF))
	if err != nil {
		return frames, err
	}

	coords := [2]image.Point{
		{X: 2 * petTileSize, Y: 0 * petTileSize},
		{X: 2 * petTileSize, Y: 1 * petTileSize},
	}
	for f, pt := range coords {
		rgba := make([]byte, petTileSize*petTileSize*4)
		dst := 0
		for y := 0; y < petTileSize; y++ {
			for x := 0; x < petTileSize; x++ {
				r, g, b, a := img.At(pt.X+x, pt.Y+y).RGBA()
				rgba[dst] = uint8(r >> 8)
				rgba[dst+1] = uint8(g >> 8)
				rgba[dst+2] = uint8(b >> 8)
				rgba[dst+3] = uint8(a >> 8)
				dst += 4
			}
		}
		frames[f] = rgba
	}
	return frames, nil
}

// petPlacement returns the 1-based terminal (row, col) for the bottom-right
// corner above the status bar.
func (v *Viewer) petPlacement() (row, col int) {
	cellW := v.term.WidthPx / v.term.Cols
	if cellW < 1 {
		cellW = 1
	}
	cellH := v.term.HeightPx / v.term.Rows
	if cellH < 1 {
		cellH = 1
	}

	petCols := (petTileSize + cellW - 1) / cellW
	petRows := (petTileSize + cellH - 1) / cellH

	bottomRow := v.term.Rows
	if v.showStatus {
		bottomRow -= 2 // keep above gap row + status bar row
	}
	row = bottomRow - petRows + 1
	if row < 1 {
		row = 1
	}
	col = v.term.Cols - petCols + 1
	if col < 1 {
		col = 1
	}
	return row, col
}

func (v *Viewer) ensurePetTransmitted() error {
	if v.petTransmitted {
		return nil
	}
	if len(v.petFrames[0]) == 0 {
		frames, err := loadOnekoSleepFrames()
		if err != nil {
			return err
		}
		v.petFrames = frames
	}
	for i := 0; i < 2; i++ {
		if err := TransmitKittyRGBA(os.Stdout, petBaseID+i, v.petFrames[i], petTileSize, petTileSize); err != nil {
			return err
		}
	}
	v.petTransmitted = true
	return nil
}

func (v *Viewer) drawPet() {
	if !v.petEnabled || v.showHelp {
		return
	}
	if err := v.ensurePetTransmitted(); err != nil {
		return
	}

	row, col := v.petPlacement()
	activeID := petBaseID + v.petFrame
	otherID := petBaseID + (1 - v.petFrame)

	var buf bytes.Buffer
	buf.WriteString("\x1b[?2026h")
	fmt.Fprintf(&buf, "\x1b[%d;%dH\x1b_Ga=p,i=%d,p=1,z=1,q=2\x1b\\", row, col, activeID)
	fmt.Fprintf(&buf, "\x1b_Ga=d,d=i,i=%d,q=2\x1b\\", otherID)
	buf.WriteString("\x1b[?2026l")
	_, _ = os.Stdout.Write(buf.Bytes())
}

func (v *Viewer) clearPet() {
	var buf bytes.Buffer
	buf.WriteString("\x1b[?2026h")
	_ = DeleteImageID(&buf, petBaseID)
	_ = DeleteImageID(&buf, petBaseID+1)
	buf.WriteString("\x1b[?2026l")
	_, _ = os.Stdout.Write(buf.Bytes())
	v.petTransmitted = false
}
