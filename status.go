// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	statusMsgTimeout   = 3 * time.Second
	statusErrTimeout   = 2 * time.Second
	statusLeftMaxWidth = 48
)

func truncateEllipsis(s string, max int) string {
	if max <= 0 {
		return ""
	}
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	if max == 1 {
		return "…"
	}
	return truncateRunes(s, max-1) + "…"
}

func truncateFilename(name string, max int) string {
	if max <= 0 {
		return ""
	}
	if utf8.RuneCountInString(name) <= max {
		return name
	}
	ext := filepath.Ext(name)
	if ext != "" && ext != name {
		extW := utf8.RuneCountInString(ext)
		if max >= extW+2 {
			stem := strings.TrimSuffix(name, ext)
			return truncateRunes(stem, max-extW-1) + "…" + ext
		}
	}
	return truncateEllipsis(name, max)
}

func formatStatusLine(text, right string, cols int, isMsg bool) (left string, rightCol int) {
	rightW := utf8.RuneCountInString(right)
	rightCol = cols - rightW + 1
	if rightCol < 1 {
		rightCol = 1
	}

	maxLeft := cols - rightW - 2
	if maxLeft > statusLeftMaxWidth {
		maxLeft = statusLeftMaxWidth
	}
	if maxLeft <= 0 {
		return "", rightCol
	}

	if isMsg {
		return truncateEllipsis(text, maxLeft), rightCol
	}

	if text == "" {
		return truncateEllipsis(appName, maxLeft), rightCol
	}

	full := appName + " ~ " + text
	if utf8.RuneCountInString(full) <= maxLeft {
		return full, rightCol
	}
	return truncateFilename(text, maxLeft), rightCol
}

func formatZoomLabel(mode fitMode, zoom float64) string {
	switch mode {
	case fitPage:
		return "fit"
	case fitWidth:
		return "width"
	default:
		return fmt.Sprintf("%d%%", int(math.Round(zoom*100)))
	}
}

func formatStatusRight(page, total int, mode fitMode, zoom float64, inverted, transparent, mono, trim bool) string {
	var parts []string
	if inverted {
		parts = append(parts, "inv")
	}
	if transparent {
		if mono {
			parts = append(parts, "mono")
		} else {
			parts = append(parts, "trans")
		}
	}
	if trim {
		parts = append(parts, "trim")
	}
	parts = append(parts, formatZoomLabel(mode, zoom))
	parts = append(parts, fmt.Sprintf("%d/%d", page+1, total))
	return strings.Join(parts, " • ")
}

func (v *Viewer) statusVisible() bool {
	return v.showStatus || v.cmdMode || v.statusErr
}

func (v *Viewer) writeStatus(w io.Writer) {
	if v.showHelp || v.showCmds {
		text := "press h or Esc to close help"
		if v.showCmds {
			text = "press c or Esc to close commands"
		}
		col := v.term.Cols - utf8.RuneCountInString(text) + 1
		if col < 1 {
			col = 1
		}
		fmt.Fprintf(w, "\x1b[%d;1H\x1b[2K\x1b[%d;%dH\x1b[2m%s\x1b[22m",
			v.term.Rows, v.term.Rows, col, text)
		return
	}
	if !v.statusVisible() {
		return
	}
	mono := v.transparent && v.pagePixelFormat() == 16
	right := formatStatusRight(v.page, v.renderer.NumPages(), v.mode, v.zoom, v.inverted, v.transparent, mono, v.trim)
	leftLabel := v.filename
	isMsg := false
	if v.cmdMode {
		leftLabel = "> " + v.cmdBuf + "_"
		isMsg = true
	} else if v.statusMsg != "" {
		leftLabel = v.statusMsg
		isMsg = true
	}
	left, rightCol := formatStatusLine(leftLabel, right, v.term.Cols, isMsg)

	fmt.Fprintf(w, "\x1b[%d;1H", v.term.Rows)
	if !v.transparent {
		fmt.Fprintf(w, "\x1b[48;5;18;97m%s\x1b[%d;1H", strings.Repeat(" ", v.term.Cols), v.term.Rows)
		if left != "" {
			fmt.Fprintf(w, "%s", left)
		}
		fmt.Fprintf(w, "\x1b[%d;%dH%s\x1b[0m", v.term.Rows, rightCol, right)
		return
	}
	fmt.Fprint(w, "\x1b[2K")
	if left != "" {
		fmt.Fprintf(w, "\x1b[%d;1H\x1b[2m%s\x1b[22m", v.term.Rows, left)
	}
	fmt.Fprintf(w, "\x1b[%d;%dH\x1b[2m%s\x1b[22m",
		v.term.Rows, rightCol, right)
}

func (v *Viewer) clearStatusRow() {
	_, _ = fmt.Fprintf(os.Stdout, "\x1b[%d;1H\x1b[2K", v.term.Rows)
}

func (v *Viewer) drawStatus() {
	var buf bytes.Buffer
	buf.WriteString("\x1b[?2026h")
	v.writeStatus(&buf)
	buf.WriteString("\x1b[?2026l")
	_, _ = os.Stdout.Write(buf.Bytes())
}
