// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import "testing"

func TestLoadOnekoFrames(t *testing.T) {
	wantLen := petTileSize * petTileSize * 4
	for _, skin := range nekoSkins {
		frames, err := loadOnekoFrames(skin.data)
		if err != nil {
			t.Fatalf("loadOnekoFrames(%s) failed: %v", skin.name, err)
		}
		for i, f := range frames {
			if len(f) != wantLen {
				t.Fatalf("%s frame %d: got %d bytes, want %d", skin.name, i, len(f), wantLen)
			}
		}
	}
}

func TestPetPlacementAndHitTest(t *testing.T) {
	v := Viewer{
		term:       &Term{Cols: 100, Rows: 40, WidthPx: 1000, HeightPx: 800},
		showStatus: true,
	}
	// cellW=10 -> petCols=4; cellH=20 -> petRows=2.
	// bottomRow = 40 - 2 = 38; row = 38 - 2 + 1 = 37; col = 100 - 4 + 1 = 97.
	row, col, _, _ := v.petPlacement()
	if row != 37 || col != 97 {
		t.Fatalf("with status: got (%d, %d), want (37, 97)", row, col)
	}
	if !v.petHitTest(97, 37) || !v.petHitTest(100, 38) || v.petHitTest(96, 37) {
		t.Fatalf("hit test failed")
	}

	v.showStatus = false
	row, col, _, _ = v.petPlacement()
	if row != 39 || col != 97 {
		t.Fatalf("without status: got (%d, %d), want (39, 97)", row, col)
	}
}

func TestPetStateMachine(t *testing.T) {
	v := Viewer{petState: petSleeping}
	v.onPetClick()
	if v.petState != petWaking {
		t.Fatalf("click sleeping: got %v, want petWaking", v.petState)
	}
	for i := 0; i < 3; i++ {
		v.stepPet()
	}
	if v.petState != petYawning {
		t.Fatalf("after waking: got %v, want petYawning", v.petState)
	}
	for i := 0; i < 5; i++ {
		v.stepPet()
	}
	if v.petState != petSitting {
		t.Fatalf("after yawning: got %v, want petSitting", v.petState)
	}
	v.onPetClick()
	if v.petState != petJumping {
		t.Fatalf("click sitting: got %v, want petJumping", v.petState)
	}
	for i := 0; i < 3; i++ {
		v.stepPet()
	}
	if v.petState != petSitting {
		t.Fatalf("after jumping: got %v, want petSitting", v.petState)
	}
	for i := 0; i < 8; i++ {
		v.stepPet()
	}
	if v.petState != petScratching {
		t.Fatalf("after sitting: got %v, want petScratching", v.petState)
	}
	for i := 0; i < 9; i++ {
		v.stepPet()
	}
	if v.petState != petSleeping {
		t.Fatalf("after scratching: got %v, want petSleeping", v.petState)
	}
}

func TestPetWakeAndSleep(t *testing.T) {
	v := Viewer{
		term:     &Term{Cols: 80, Rows: 24, WidthPx: 800, HeightPx: 600},
		renderer: &Renderer{numPages: 3},
		petState: petSleeping,
	}

	v.wakePet()
	if !v.petEnabled || !v.petAwake || v.petState != petWaking {
		t.Fatalf("wakePet: enabled=%v awake=%v state=%v", v.petEnabled, v.petAwake, v.petState)
	}

	// Step through waking -> yawning -> sitting -> scratching -> stays sitting while petAwake.
	for i := 0; i < 3+5+8+9; i++ {
		v.stepPet()
	}
	if v.petState != petSitting {
		t.Fatalf("while petAwake after scratching: got %v, want petSitting", v.petState)
	}

	// Reaching bottom of last page allows neko to sleep again.
	v.page = 2
	v.panY = 100
	if !v.atBottomOfLastPage(500, 600) {
		t.Fatal("expected atBottomOfLastPage to be true")
	}

	v.sleepPet()
	if v.petAwake || v.petState != petSleeping {
		t.Fatalf("sleepPet: awake=%v state=%v", v.petAwake, v.petState)
	}
}

func TestCyclePetSkin(t *testing.T) {
	v := Viewer{
		term: &Term{Cols: 80, Rows: 24, WidthPx: 800, HeightPx: 600},
	}
	want := []string{"dog", "vaporwave", "cat"}
	for _, w := range want {
		if got := v.cyclePetSkin(); got != w {
			t.Fatalf("cyclePetSkin: got %q, want %q", got, w)
		}
	}
}
