// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"
)

const (
	appName       = "otium"
	pkgID         = "otium-pdf-reader"
	repoURL       = "https://github.com/sakibreza229/otium-pdf-reader"
	copyrightLine = "Copyright (C) 2026 Sakib Reza"
	licenseID     = "AGPL-3.0-or-later"
)

type helpItem struct {
	keys string
	desc string
}

type helpGroup struct {
	title string
	items []helpItem
}

var helpGroups = []helpGroup{
	{
		title: "Navigate",
		items: []helpItem{
			{"n  Space  PageDown", "next page"},
			{"p  PageUp", "previous page"},
			{"g  G", "first / last page"},
			{"j  Down", "scroll down (next page at the bottom)"},
			{"k  Up", "scroll up (previous page at the top)"},
			{"Left  Right", "pan left / right"},
		},
	},
	{
		title: "View",
		items: []helpItem{
			{"+  =", "zoom in"},
			{"-", "zoom out"},
			{"0", "fit page"},
			{"w", "fit width / fit page"},
			{"i", "invert colors"},
			{"m", "trim margins"},
			{"t", "full-color transparency"},
			{"T", "theme-aware transparency"},
			{"s", "status line"},
			{"o", "toggle sleeping neko"},
			{"O", "cycle neko preset"},
		},
	},
	{
		title: "Other",
		items: []helpItem{
			{">", "command prompt"},
			{"c", "commands list"},
			{"h  Esc", "close this help"},
			{"q  Ctrl+C", "quit"},
		},
	},
}

var helpIntro = []string{
	"A minimal, distraction-free PDF viewer for the Kitty terminal.",
	"Just the page: no menus, no clutter, no extras. Fast, light, and out of your way.",
}

var helpFooter = []string{
	"Built and tested for Kitty only.",
	"Found a problem? Open an issue: " + repoURL + "/issues",
	appName + " " + version,
}

var cmdGroups = []helpGroup{
	{
		title: "Commands",
		items: []helpItem{
			{"<page>", "jump to page number"},
			{"first", "first page"},
			{"last", "last page"},
			{"neko", "toggle sleeping neko"},
			{"neko wake", "wake neko until last page is read"},
			{"neko sleep", "put neko back to sleep"},
			{"neko change", "cycle neko preset (cat/dog/vaporwave)"},
			{"status", "toggle status line"},
			{"cmds  c", "show this commands list"},
			{"help  h", "show help"},
			{"quit  q", "quit"},
		},
	},
	{
		title: "Size (size <mode>)",
		items: []helpItem{
			{"size fit", "fit page"},
			{"size width", "fit width"},
			{"size normal", "reset zoom to 100%"},
		},
	},
	{
		title: "Mode (mode <mode>)",
		items: []helpItem{
			{"mode invert", "invert colors (alias: inv)"},
			{"mode transparent", "full-color transparency (alias: trans)"},
			{"mode mono", "theme-aware monochrome transparency"},
			{"mode trim", "trim margins"},
		},
	},
}

var cmdIntro = []string{
	"Press > to open the command prompt, type a command, and press Enter.",
}

func maxGroupKeyWidth(groups []helpGroup) int {
	w := 0
	for _, g := range groups {
		for _, it := range g.items {
			if n := utf8.RuneCountInString(it.keys); n > w {
				w = n
			}
		}
	}
	return w
}

func maxHelpKeyWidth() int {
	return maxGroupKeyWidth(helpGroups)
}

// wrapText wraps s on word boundaries to fit within width runes.
func wrapText(s string, width int) []string {
	if width <= 0 {
		return []string{s}
	}
	words := strings.Fields(s)
	if len(words) == 0 {
		return []string{""}
	}
	var lines []string
	cur := ""
	curLen := 0
	for _, w := range words {
		wLen := utf8.RuneCountInString(w)
		if curLen == 0 {
			for wLen > width {
				runes := []rune(w)
				lines = append(lines, string(runes[:width]))
				w = string(runes[width:])
				wLen = len(runes) - width
			}
			cur = w
			curLen = wLen
		} else if curLen+1+wLen <= width {
			cur += " " + w
			curLen += 1 + wLen
		} else {
			lines = append(lines, cur)
			cur = ""
			curLen = 0
			for wLen > width {
				runes := []rune(w)
				lines = append(lines, string(runes[:width]))
				w = string(runes[width:])
				wLen = len(runes) - width
			}
			cur = w
			curLen = wLen
		}
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	return lines
}

func truncateRunes(s string, max int) string {
	if max <= 0 {
		return ""
	}
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	return string([]rune(s)[:max])
}

func buildHelpLines(maxWidth int, styled bool) ([]string, int) {
	return buildOverlayLines(appName, helpIntro, helpGroups, helpFooter, maxWidth, styled)
}

func buildCmdLines(maxWidth int, styled bool) ([]string, int) {
	return buildOverlayLines(appName+" commands", cmdIntro, cmdGroups, nil, maxWidth, styled)
}

func buildOverlayLines(title string, intro []string, groups []helpGroup, footer []string, maxWidth int, styled bool) ([]string, int) {
	if maxWidth < 20 {
		maxWidth = 20
	}
	keyW := maxGroupKeyWidth(groups)
	var lines []string
	blockW := 0

	trackWidth := func(s string) {
		if n := utf8.RuneCountInString(s); n > blockW {
			blockW = n
		}
	}

	dim := func(s string) string {
		if !styled {
			return s
		}
		return "\x1b[2m" + s + "\x1b[22m"
	}
	bold := func(s string) string {
		if !styled {
			return s
		}
		return "\x1b[1m" + s + "\x1b[22m"
	}

	// Title
	trackWidth(title)
	lines = append(lines, bold(title))

	// Intro
	for _, p := range intro {
		for _, wl := range wrapText(p, maxWidth) {
			trackWidth(wl)
			lines = append(lines, dim(wl))
		}
	}

	// Groups
	for _, g := range groups {
		lines = append(lines, "")
		trackWidth(g.title)
		lines = append(lines, dim(g.title))
		for _, it := range g.items {
			const indent = "  "
			const gap = "    "
			prefixLen := len(indent) + keyW + len(gap)
			desc := it.desc
			if prefixLen+utf8.RuneCountInString(desc) > maxWidth {
				desc = truncateRunes(desc, maxWidth-prefixLen)
			}
			paddedKeys := it.keys + strings.Repeat(" ", keyW-utf8.RuneCountInString(it.keys))
			plain := indent + paddedKeys + gap + desc
			trackWidth(plain)
			if styled {
				lines = append(lines, fmt.Sprintf("%s%s%s%s", indent, bold(paddedKeys), gap, desc))
			} else {
				lines = append(lines, plain)
			}
		}
	}

	// Footer
	if len(footer) > 0 {
		lines = append(lines, "")
		for _, f := range footer {
			if f == "" {
				continue
			}
			for _, wl := range wrapText(f, maxWidth) {
				trackWidth(wl)
				lines = append(lines, dim(wl))
			}
		}
	}

	if blockW > maxWidth {
		blockW = maxWidth
	}
	return lines, blockW
}

func (v *Viewer) drawHelp() {
	v.drawOverlay(buildHelpLines)
}

func (v *Viewer) drawCmds() {
	v.drawOverlay(buildCmdLines)
}

func (v *Viewer) drawOverlay(build func(int, bool) ([]string, int)) {
	var buf bytes.Buffer
	buf.WriteString("\x1b[?2026h")
	_ = DeleteAllImages(&buf)
	v.activeID = 0
	v.petTransmitted = false
	for r := 1; r <= v.term.Rows; r++ {
		fmt.Fprintf(&buf, "\x1b[%d;1H\x1b[2K", r)
	}
	v.writeStatus(&buf)

	maxW := v.term.Cols - 2
	if maxW > 76 {
		maxW = 76
	}
	if maxW < 20 {
		maxW = v.term.Cols
	}
	lines, blockW := build(maxW, true)

	startCol := 1
	if v.term.Cols > blockW {
		startCol = 1 + (v.term.Cols-blockW)/2
	}
	availRows := v.term.Rows - 1 // keep bottom row for status
	startRow := 1
	if availRows > len(lines) {
		startRow = 1 + (availRows-len(lines))/2
	}

	for i, line := range lines {
		row := startRow + i
		if row > availRows {
			break
		}
		fmt.Fprintf(&buf, "\x1b[%d;%dH%s", row, startCol, line)
	}
	buf.WriteString("\x1b[?2026l")
	_, _ = os.Stdout.Write(buf.Bytes())
}
