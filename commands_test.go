// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import "testing"

func TestExecCommand(t *testing.T) {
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

	quit, err := v.execCommand("quit", setMsg)
	if !quit || err != nil {
		t.Fatalf("quit: got (%v, %v), want (true, nil)", quit, err)
	}

	quit, err = v.execCommand("neko", setMsg)
	if quit || err != nil || !v.petEnabled || lastMsg != "neko on" || lastErr {
		t.Fatalf("neko: pet=%v msg=(%q,%v)", v.petEnabled, lastMsg, lastErr)
	}

	quit, err = v.execCommand("mode invert", setMsg)
	if quit || err != nil || !v.inverted || lastMsg != "invert on" || lastErr {
		t.Fatalf("mode invert: inv=%v msg=(%q,%v)", v.inverted, lastMsg, lastErr)
	}

	quit, err = v.execCommand("mode unknown", setMsg)
	if quit || err != nil || lastMsg != "unknown cmd, press h for help" || !lastErr {
		t.Fatalf("mode unknown: msg=(%q,%v)", lastMsg, lastErr)
	}

	quit, err = v.execCommand("size", setMsg)
	if quit || err != nil || lastMsg != "unknown cmd, press h for help" || !lastErr {
		t.Fatalf("size missing subcmd: msg=(%q,%v)", lastMsg, lastErr)
	}
}
