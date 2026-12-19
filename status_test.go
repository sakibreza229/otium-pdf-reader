// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"testing"
	"unicode/utf8"
)

func TestFormatStatusLine(t *testing.T) {
	// Normal: "otium ~ <filename>" when it fits.
	left, col := formatStatusLine("paper.pdf", "1/10 • 100%", 80, false)
	if left != "otium ~ paper.pdf" || col != 70 {
		t.Fatalf("wide: got (%q, %d), want (%q, 70)", left, col, "otium ~ paper.pdf")
	}

	// Drops "otium ~ " first if full string doesn't fit, keeping full filename.
	left, col = formatStatusLine("very-long-name.pdf", "1/10 • 100%", 32, false)
	if left != "very-long-name.pdf" || col != 22 {
		t.Fatalf("drop prefix: got (%q, %d), want (%q, 22)", left, col, "very-long-name.pdf")
	}

	// Truncates filename keeping extension when filename alone exceeds maxLeft.
	left, col = formatStatusLine("very-long-document-name.pdf", "1/10 • 100%", 30, false)
	if left != "very-long-do….pdf" || col != 20 {
		t.Fatalf("truncated name: got (%q, %d), want (%q, 20)", left, col, "very-long-do….pdf")
	}

	// Ultra narrow: no room for left text.
	left, col = formatStatusLine("paper.pdf", "1/10 • 100%", 11, false)
	if left != "" || col != 1 {
		t.Fatalf("ultra narrow: got (%q, %d)", left, col)
	}

	// Status/error message: shown alone without "otium ~ " prefix.
	left, col = formatStatusLine("unknown key, press h for help", "1/10 • 100%", 80, true)
	if left != "unknown key, press h for help" || col != 70 {
		t.Fatalf("status error: got (%q, %d)", left, col)
	}

	// Wide terminal: left side is capped at statusLeftMaxWidth to protect right side.
	longName := "this-is-an-extremely-long-pdf-filename-that-exceeds-forty-eight-runes.pdf"
	left, col = formatStatusLine(longName, "1/10 • 100%", 120, false)
	if utf8.RuneCountInString(left) != statusLeftMaxWidth || col != 110 {
		t.Fatalf("max width cap: got len=%d (%q), col=%d", utf8.RuneCountInString(left), left, col)
	}
}

func TestFormatZoomLabel(t *testing.T) {
	if got := formatZoomLabel(fitPage, 1.42); got != "fit" {
		t.Fatalf("fitPage: got %q, want %q", got, "fit")
	}
	if got := formatZoomLabel(fitWidth, 1.85); got != "width" {
		t.Fatalf("fitWidth: got %q, want %q", got, "width")
	}
	if got := formatZoomLabel(fitCustom, 1.246); got != "125%" {
		t.Fatalf("fitCustom: got %q, want %q", got, "125%")
	}
}

func TestFormatStatusRight(t *testing.T) {
	if got := formatStatusRight(2, 10, fitPage, 1.0, false, false, false, false); got != "fit • 3/10" {
		t.Fatalf("default: got %q, want %q", got, "fit • 3/10")
	}
	if got := formatStatusRight(0, 5, fitWidth, 1.5, true, true, false, true); got != "inv • trans • trim • width • 1/5" {
		t.Fatalf("full-color trans: got %q", got)
	}
	if got := formatStatusRight(4, 20, fitCustom, 1.25, false, true, true, true); got != "mono • trim • 125% • 5/20" {
		t.Fatalf("mono trans: got %q", got)
	}
}
