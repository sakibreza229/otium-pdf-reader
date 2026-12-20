// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import "testing"

func TestParseKeys(t *testing.T) {
	in := []byte("j\x1b[A\x1b[B\x1b[C\x1b[D\x1b[5~\x1b[6~\x1b[<64;10;20M\x1b[<65;10;20M\x1b[<68;10;20M\x1b[<69;10;20M\x1b[<0;10;20Mq")
	evs := parseKeys(in)
	want := []keyCode{
		keyRune, keyUp, keyDown, keyRight, keyLeft, keyPageUp, keyPageDown,
		keyUp, keyDown, keyLeft, keyRight, keyClick, keyRune,
	}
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

func TestCommandModeInput(t *testing.T) {
	v := Viewer{
		term:       &Term{Cols: 80, Rows: 24, WidthPx: 800, HeightPx: 600},
		renderer:   &Renderer{numPages: 5},
		showStatus: true,
	}
	var lastMsg string
	var lastErr bool
	setMsg := func(msg string, isErr bool) {
		lastMsg = msg
		lastErr = isErr
	}

	// '>' enters command mode.
	quit, err := v.handleKey(keyEvent{code: keyRune, r: '>'}, setMsg)
	if quit || err != nil || !v.cmdMode || v.cmdBuf != "" {
		t.Fatalf("enter cmd mode: quit=%v err=%v cmdMode=%v buf=%q", quit, err, v.cmdMode, v.cmdBuf)
	}

	// Typing "bad" + Backspace + "d" -> "bad".
	for _, ch := range []byte("bad") {
		_, _ = v.handleKey(keyEvent{code: keyRune, r: ch}, setMsg)
	}
	if v.cmdBuf != "bad" {
		t.Fatalf("after typing: got %q, want %q", v.cmdBuf, "bad")
	}

	// Enter executes unknown command -> error status message.
	_, _ = v.handleKey(keyEvent{code: keyRune, r: '\r'}, setMsg)
	if v.cmdMode || v.cmdBuf != "" {
		t.Fatalf("after enter: cmdMode=%v buf=%q", v.cmdMode, v.cmdBuf)
	}
	if lastMsg != "unknown cmd, press h for help" || !lastErr {
		t.Fatalf("unknown cmd msg: got (%q, %v)", lastMsg, lastErr)
	}

	// "quit" command returns quit=true.
	_, _ = v.handleKey(keyEvent{code: keyRune, r: '>'}, setMsg)
	for _, ch := range []byte("quit") {
		_, _ = v.handleKey(keyEvent{code: keyRune, r: ch}, setMsg)
	}
	quit, err = v.handleKey(keyEvent{code: keyRune, r: '\r'}, setMsg)
	if !quit || err != nil {
		t.Fatalf("quit cmd: quit=%v err=%v", quit, err)
	}
}
