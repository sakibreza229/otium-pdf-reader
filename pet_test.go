// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import "testing"

func TestLoadOnekoSleepFrames(t *testing.T) {
	frames, err := loadOnekoSleepFrames()
	if err != nil {
		t.Fatalf("loadOnekoSleepFrames failed: %v", err)
	}
	wantLen := petTileSize * petTileSize * 4
	for i, f := range frames {
		if len(f) != wantLen {
			t.Fatalf("frame %d: got %d bytes, want %d", i, len(f), wantLen)
		}
	}
}

func TestPetPlacement(t *testing.T) {
	v := Viewer{
		term:       &Term{Cols: 100, Rows: 40, WidthPx: 1000, HeightPx: 800},
		showStatus: true,
	}
	// cellW=10 -> petCols=4; cellH=20 -> petRows=2.
	// bottomRow = 40 - 2 = 38; row = 38 - 2 + 1 = 37; col = 100 - 4 + 1 = 97.
	row, col := v.petPlacement()
	if row != 37 || col != 97 {
		t.Fatalf("with status: got (%d, %d), want (37, 97)", row, col)
	}

	v.showStatus = false
	row, col = v.petPlacement()
	if row != 39 || col != 97 {
		t.Fatalf("without status: got (%d, %d), want (39, 97)", row, col)
	}
}
