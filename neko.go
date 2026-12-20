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
var onekoCatGIF []byte

//go:embed assets/oneko-dog.gif
var onekoDogGIF []byte

//go:embed assets/oneko-vaporwave.gif
var onekoVaporwaveGIF []byte

var nekoSkins = []struct {
	name string
	data []byte
}{
	{name: "cat", data: onekoCatGIF},
	{name: "dog", data: onekoDogGIF},
	{name: "vaporwave", data: onekoVaporwaveGIF},
}

const (
	petTileSize    = 32
	petBaseID      = 10
	petFramePeriod = 350 * time.Millisecond
)

type petState int

const (
	petSleeping petState = iota
	petWaking
	petYawning
	petSitting
	petJumping
	petScratching
)

const (
	frameSleep1 = iota
	frameSleep2
	frameAlert
	frameYawn
	frameIdle
	frameJump1
	frameJump2
	frameScratch1
	frameScratch2
	frameScratch3
	petFrameCount
)

var petFrameCoords = [petFrameCount]image.Point{
	frameSleep1:   {X: 2 * petTileSize, Y: 0 * petTileSize},
	frameSleep2:   {X: 2 * petTileSize, Y: 1 * petTileSize},
	frameAlert:    {X: 7 * petTileSize, Y: 3 * petTileSize},
	frameYawn:     {X: 3 * petTileSize, Y: 2 * petTileSize},
	frameIdle:     {X: 3 * petTileSize, Y: 3 * petTileSize},
	frameJump1:    {X: 1 * petTileSize, Y: 2 * petTileSize},
	frameJump2:    {X: 1 * petTileSize, Y: 3 * petTileSize},
	frameScratch1: {X: 5 * petTileSize, Y: 0 * petTileSize},
	frameScratch2: {X: 6 * petTileSize, Y: 0 * petTileSize},
	frameScratch3: {X: 7 * petTileSize, Y: 0 * petTileSize},
}

// loadOnekoFrames decodes the given oneko sprite sheet and returns all
// 32x32 animation frames as tightly packed RGBA byte slices.
func loadOnekoFrames(data []byte) ([petFrameCount][]byte, error) {
	var frames [petFrameCount][]byte
	img, err := gif.Decode(bytes.NewReader(data))
	if err != nil {
		return frames, err
	}

	for f, pt := range petFrameCoords {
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

// petPlacement returns the 1-based terminal (row, col) and cell size (petRows, petCols)
// for the bottom-right corner above the status bar.
func (v *Viewer) petPlacement() (row, col, petRows, petCols int) {
	cellW := v.term.WidthPx / v.term.Cols
	if cellW < 1 {
		cellW = 1
	}
	cellH := v.term.HeightPx / v.term.Rows
	if cellH < 1 {
		cellH = 1
	}

	petCols = (petTileSize + cellW - 1) / cellW
	petRows = (petTileSize + cellH - 1) / cellH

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
	return row, col, petRows, petCols
}

func (v *Viewer) petHitTest(x, y int) bool {
	row, col, petRows, petCols := v.petPlacement()
	return x >= col && x < col+petCols && y >= row && y < row+petRows
}

func (v *Viewer) onPetClick() {
	switch v.petState {
	case petSleeping:
		v.petState = petWaking
		v.petTicks = 0
		v.drawPet()
	case petSitting:
		v.petState = petJumping
		v.petTicks = 0
		v.drawPet()
	}
}

func (v *Viewer) stepPet() {
	v.petTicks++
	switch v.petState {
	case petWaking:
		if v.petTicks >= 3 {
			v.petState = petYawning
			v.petTicks = 0
		}
	case petYawning:
		if v.petTicks >= 5 {
			v.petState = petSitting
			v.petTicks = 0
		}
	case petSitting:
		if v.petTicks >= 8 {
			v.petState = petScratching
			v.petTicks = 0
		}
	case petJumping:
		if v.petTicks >= 3 {
			v.petState = petSitting
			v.petTicks = 0
		}
	case petScratching:
		if v.petTicks >= 9 {
			if v.petAwake {
				v.petState = petSitting
			} else {
				v.petState = petSleeping
			}
			v.petTicks = 0
		}
	}
}

func (v *Viewer) atBottomOfLastPage(cropH, imgH int) bool {
	if v.renderer == nil || v.page != v.renderer.NumPages()-1 {
		return false
	}
	return v.panY+cropH >= imgH
}

func (v *Viewer) wakePet() {
	v.petEnabled = true
	v.petAwake = true
	if v.petState == petSleeping {
		v.petState = petWaking
		v.petTicks = 0
	}
	v.drawPet()
}

func (v *Viewer) sleepPet() {
	v.petEnabled = true
	v.petAwake = false
	v.petState = petSleeping
	v.petTicks = 0
	v.drawPet()
}

func (v *Viewer) currentPetFrame() int {
	switch v.petState {
	case petWaking:
		return frameAlert
	case petYawning:
		return frameYawn
	case petSitting:
		return frameIdle
	case petJumping:
		if v.petTicks%2 == 0 {
			return frameJump1
		}
		return frameJump2
	case petScratching:
		return frameScratch1 + (v.petTicks % 3)
	default:
		if (v.petTicks/2)%2 == 0 {
			return frameSleep1
		}
		return frameSleep2
	}
}

func (v *Viewer) cyclePetSkin() string {
	v.petSkin = (v.petSkin + 1) % len(nekoSkins)
	v.petTransmitted = false
	v.petFrames = [petFrameCount][]byte{}
	v.petEnabled = true
	v.drawPet()
	return nekoSkins[v.petSkin].name
}

func (v *Viewer) ensurePetTransmitted() error {
	if v.petTransmitted {
		return nil
	}
	if len(v.petFrames[0]) == 0 {
		skin := nekoSkins[v.petSkin%len(nekoSkins)]
		frames, err := loadOnekoFrames(skin.data)
		if err != nil {
			return err
		}
		v.petFrames = frames
	}
	for i := 0; i < petFrameCount; i++ {
		if err := TransmitKittyRGBA(os.Stdout, petBaseID+i, v.petFrames[i], petTileSize, petTileSize); err != nil {
			return err
		}
	}
	v.petTransmitted = true
	return nil
}

func (v *Viewer) drawPet() {
	if !v.petEnabled || v.showHelp || v.showCmds {
		return
	}
	if err := v.ensurePetTransmitted(); err != nil {
		return
	}

	row, col, _, _ := v.petPlacement()
	if v.petState == petJumping && row > 1 {
		row--
	}
	activeID := petBaseID + v.currentPetFrame()

	var buf bytes.Buffer
	buf.WriteString("\x1b[?2026h")
	fmt.Fprintf(&buf, "\x1b[%d;%dH\x1b_Ga=p,i=%d,p=1,z=1,C=1,q=2\x1b\\", row, col, activeID)
	if v.petLastID != 0 && v.petLastID != activeID {
		_ = DeleteImageID(&buf, v.petLastID)
	}
	v.petLastID = activeID
	buf.WriteString("\x1b[?2026l")
	_, _ = os.Stdout.Write(buf.Bytes())
}

func (v *Viewer) clearPet() {
	var buf bytes.Buffer
	buf.WriteString("\x1b[?2026h")
	for i := 0; i < petFrameCount; i++ {
		_ = DeleteImageID(&buf, petBaseID+i)
	}
	buf.WriteString("\x1b[?2026l")
	_, _ = os.Stdout.Write(buf.Bytes())
	v.petTransmitted = false
	v.petLastID = 0
}
