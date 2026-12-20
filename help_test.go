// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestBuildHelpLinesAlignment(t *testing.T) {
	lines, blockW := buildHelpLines(80, false)
	if blockW <= 0 || blockW > 80 {
		t.Fatalf("unexpected blockW=%d", blockW)
	}
	if lines[0] != appName {
		t.Fatalf("title=%q, want %q", lines[0], appName)
	}

	// All item descriptions must start at the same column: 2 (indent) + maxHelpKeyWidth() + 4 (gap).
	wantCol := 2 + maxHelpKeyWidth() + 4
	for _, line := range lines {
		if strings.HasPrefix(line, "  ") {
			if strings.HasSuffix(line, "    next page") {
				if idx := strings.Index(line, "next page"); idx != wantCol {
					t.Fatalf("next page at col %d, want %d in %q", idx, wantCol, line)
				}
			}
			if strings.HasSuffix(line, "    quit") {
				if idx := strings.Index(line, "quit"); idx != wantCol {
					t.Fatalf("quit at col %d, want %d in %q", idx, wantCol, line)
				}
			}
		}
		if strings.Contains(line, "\x1b[") {
			t.Fatalf("plain help must not contain escape codes: %q", line)
		}
	}
}

func TestBuildHelpLinesNarrowWrap(t *testing.T) {
	const width = 40
	lines, blockW := buildHelpLines(width, false)
	if blockW > width {
		t.Fatalf("blockW=%d exceeds width=%d", blockW, width)
	}
	for _, line := range lines {
		if n := utf8.RuneCountInString(line); n > width {
			t.Fatalf("line exceeds width %d (%d runes): %q", width, n, line)
		}
	}
}

func TestBuildCmdLines(t *testing.T) {
	lines, blockW := buildCmdLines(80, false)
	if blockW <= 0 || blockW > 80 {
		t.Fatalf("unexpected blockW=%d", blockW)
	}
	if lines[0] != appName+" commands" {
		t.Fatalf("title=%q, want %q", lines[0], appName+" commands")
	}
	joined := strings.Join(lines, "\n")
	for _, want := range []string{"size fit", "size normal", "mode invert", "mode transparent", "neko", "status", "quit"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("missing %q in commands overlay", want)
		}
	}
}
