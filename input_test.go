// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import "testing"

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
