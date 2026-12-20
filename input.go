// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"strings"
)

type keyCode int

const (
	keyRune keyCode = iota
	keyUp
	keyDown
	keyLeft
	keyRight
	keyPageUp
	keyPageDown
	keyClick
)

type keyEvent struct {
	code keyCode
	r    byte
	x    int
	y    int
}

func parseKeys(buf []byte) []keyEvent {
	var out []keyEvent
	for i := 0; i < len(buf); i++ {
		b := buf[i]
		if b != 0x1b {
			out = append(out, keyEvent{code: keyRune, r: b})
			continue
		}
		// Escape sequence
		if i+2 < len(buf) && buf[i+1] == '[' {
			switch buf[i+2] {
			case 'A':
				out = append(out, keyEvent{code: keyUp})
				i += 2
				continue
			case 'B':
				out = append(out, keyEvent{code: keyDown})
				i += 2
				continue
			case 'C':
				out = append(out, keyEvent{code: keyRight})
				i += 2
				continue
			case 'D':
				out = append(out, keyEvent{code: keyLeft})
				i += 2
				continue
			case '5':
				if i+3 < len(buf) && buf[i+3] == '~' {
					out = append(out, keyEvent{code: keyPageUp})
					i += 3
					continue
				}
			case '6':
				if i+3 < len(buf) && buf[i+3] == '~' {
					out = append(out, keyEvent{code: keyPageDown})
					i += 3
					continue
				}
			case '<':
				// SGR mouse event: \x1b[<button;x;yM (or m)
				if btn, x, y, press, end, ok := parseSGRMouse(buf[i+3:]); ok {
					if btn&64 != 0 {
						// Bit 6 (64) = scroll wheel; bit 2 (4) = Shift; bit 0 (1) = down/right.
						shift := btn&4 != 0
						switch {
						case btn&1 == 0 && !shift:
							out = append(out, keyEvent{code: keyUp})
						case btn&1 != 0 && !shift:
							out = append(out, keyEvent{code: keyDown})
						case btn&1 == 0 && shift:
							out = append(out, keyEvent{code: keyLeft})
						case btn&1 != 0 && shift:
							out = append(out, keyEvent{code: keyRight})
						}
					} else if press && btn&3 == 0 {
						out = append(out, keyEvent{code: keyClick, x: x, y: y})
					}
					i += 3 + end
					continue
				}
			}
		}
		out = append(out, keyEvent{code: keyRune, r: b})
	}
	return out
}

// parseSGRMouse parses "<btn>;<x>;<y>M" (or 'm') after "\x1b[<".
// Returns button, 1-based (x, y), whether it's a press ('M'), and the index of 'M'/'m'.
func parseSGRMouse(b []byte) (btn, x, y int, press bool, end int, ok bool) {
	var vals [3]int
	field := 0
	hasDigit := false
	for i, c := range b {
		if c >= '0' && c <= '9' {
			if field < 3 {
				vals[field] = vals[field]*10 + int(c-'0')
				hasDigit = true
			}
		} else if c == ';' {
			if !hasDigit || field >= 2 {
				return 0, 0, 0, false, i, true
			}
			field++
			hasDigit = false
		} else if c == 'M' || c == 'm' {
			if field != 2 || !hasDigit {
				return 0, 0, 0, false, i, true
			}
			return vals[0], vals[1], vals[2], c == 'M', i, true
		}
	}
	return 0, 0, 0, false, 0, false
}

// drainVerticalKeys discards queued Up/Down/j/k events from a wheel burst.
func drainVerticalKeys(ch chan keyEvent) {
	n := len(ch)
	for i := 0; i < n; i++ {
		select {
		case ev := <-ch:
			if ev.code == keyUp || ev.code == keyDown ||
				(ev.code == keyRune && (ev.r == 'j' || ev.r == 'k')) {
				continue
			}
			// Re-queue non-vertical keys.
			select {
			case ch <- ev:
			default:
			}
		default:
			return
		}
	}
}

func (v *Viewer) handleKey(ev keyEvent, setStatusMsg func(string, bool)) (quit bool, err error) {
	if v.cmdMode {
		return v.handleCmdKey(ev, setStatusMsg)
	}

	stepX := v.term.WidthPx / 8
	if stepX < 40 {
		stepX = 40
	}
	stepY := v.availHeightPx() / 8
	if stepY < 40 {
		stepY = 40
	}

	switch ev.code {
	case keyPageUp:
		if v.showHelp || v.showCmds {
			return false, nil
		}
		return false, v.goToPage(v.page-1, false)
	case keyPageDown:
		if v.showHelp || v.showCmds {
			return false, nil
		}
		return false, v.goToPage(v.page+1, false)
	case keyUp:
		if v.showHelp || v.showCmds {
			return false, nil
		}
		return false, v.pan(0, -stepY)
	case keyDown:
		if v.showHelp || v.showCmds {
			return false, nil
		}
		return false, v.pan(0, stepY)
	case keyLeft:
		if v.showHelp || v.showCmds {
			return false, nil
		}
		return false, v.pan(-stepX, 0)
	case keyRight:
		if v.showHelp || v.showCmds {
			return false, nil
		}
		return false, v.pan(stepX, 0)
	case keyClick:
		if v.petEnabled && !v.showHelp && !v.showCmds && v.petHitTest(ev.x, ev.y) {
			v.onPetClick()
		}
		return false, nil
	case keyRune:
		switch ev.r {
		case 'q', 3:
			return true, nil
		case 'h':
			v.showCmds = false
			v.showHelp = !v.showHelp
			if v.showHelp {
				v.drawHelp()
			} else {
				return false, v.drawCurrentClearRows(true)
			}
			return false, nil
		case 'c':
			v.showHelp = false
			v.showCmds = !v.showCmds
			if v.showCmds {
				v.drawCmds()
			} else {
				return false, v.drawCurrentClearRows(true)
			}
			return false, nil
		case 0x1b:
			if v.showHelp || v.showCmds {
				v.showHelp = false
				v.showCmds = false
				return false, v.drawCurrentClearRows(true)
			}
			return false, nil
		}
		if v.showHelp || v.showCmds {
			return false, nil
		}
		switch ev.r {
		case '+', '=':
			v.setZoom(v.zoom * 1.2)
		case '-':
			v.setZoom(v.zoom / 1.2)
		case '0':
			v.mode = fitPage
			v.panX, v.panY = 0, 0
			v.recomputeFitZoom()
			v.requestRender()
			setStatusMsg("fit page", false)
		case 'w':
			if v.mode == fitWidth {
				v.mode = fitPage
				setStatusMsg("fit page", false)
			} else {
				v.mode = fitWidth
				setStatusMsg("fit width", false)
			}
			v.panX, v.panY = 0, 0
			v.recomputeFitZoom()
			v.requestRender()
		case 'j':
			return false, v.pan(0, stepY)
		case 'k':
			return false, v.pan(0, -stepY)
		case 'i':
			v.inverted = !v.inverted
			if err := v.drawCurrent(); err != nil {
				return false, err
			}
			if v.inverted {
				setStatusMsg("invert on", false)
			} else {
				setStatusMsg("invert off", false)
			}
		case 't':
			v.transparent = !v.transparent || !v.colorTransparency
			v.colorTransparency = v.transparent
			if err := v.drawCurrent(); err != nil {
				return false, err
			}
			if v.transparent {
				setStatusMsg("transparency on", false)
			} else {
				setStatusMsg("transparency off", false)
			}
		case 'T':
			v.transparent = !v.transparent || v.colorTransparency
			v.colorTransparency = false
			if err := v.drawCurrent(); err != nil {
				return false, err
			}
			if v.transparent {
				setStatusMsg("mono transparency on", false)
			} else {
				setStatusMsg("transparency off", false)
			}
		case 'm':
			v.trim = !v.trim
			if v.trim {
				v.ensureTrimBox()
			}
			v.panX, v.panY = 0, 0
			v.recomputeFitZoom()
			v.requestRender()
			if v.trim {
				setStatusMsg("trim margins on", false)
			} else {
				setStatusMsg("trim margins off", false)
			}
		case 's':
			v.showStatus = !v.showStatus
			saveStatusVisible(v.showStatus)
			if v.mode == fitPage {
				v.recomputeFitZoom()
				v.requestRender()
				return false, nil
			}
			return false, v.drawCurrent()
		case 'o':
			v.petEnabled = !v.petEnabled
			if v.petEnabled {
				v.drawPet()
				setStatusMsg("neko on", false)
			} else {
				v.clearPet()
				setStatusMsg("neko off", false)
			}
		case 'O':
			skin := v.cyclePetSkin()
			setStatusMsg("neko: "+skin, false)
		case 'n', ' ':
			return false, v.goToPage(v.page+1, false)
		case 'p':
			return false, v.goToPage(v.page-1, false)
		case 'g':
			if err := v.goToPage(0, false); err != nil {
				return false, err
			}
			setStatusMsg("first page", false)
		case 'G':
			if err := v.goToPage(v.renderer.NumPages()-1, false); err != nil {
				return false, err
			}
			setStatusMsg("last page", false)
		case '>':
			wasVisible := v.statusVisible()
			v.cmdMode = true
			v.cmdBuf = ""
			if !wasVisible {
				return false, v.redrawForStatusChange()
			}
			v.drawStatus()
		default:
			setStatusMsg("unknown key, press h for help", true)
		}
	}
	return false, nil
}

func (v *Viewer) handleCmdKey(ev keyEvent, setStatusMsg func(string, bool)) (quit bool, err error) {
	if ev.code != keyRune {
		return false, nil
	}
	switch ev.r {
	case 0x1b, 3: // Esc or Ctrl+C
		v.cmdMode = false
		v.cmdBuf = ""
		if v.showStatus {
			v.drawStatus()
		} else {
			return false, v.redrawForStatusChange()
		}
	case 0x7f, 0x08: // Backspace
		if len(v.cmdBuf) > 0 {
			v.cmdBuf = v.cmdBuf[:len(v.cmdBuf)-1]
			v.drawStatus()
		} else {
			v.cmdMode = false
			if v.showStatus {
				v.drawStatus()
			} else {
				return false, v.redrawForStatusChange()
			}
		}
	case '\r', '\n':
		cmd := strings.TrimSpace(v.cmdBuf)
		v.cmdMode = false
		v.cmdBuf = ""
		quit, err := v.execCommand(cmd, setStatusMsg)
		if err != nil || quit || v.showHelp || v.showCmds {
			return quit, err
		}
		if !v.statusVisible() {
			return false, v.redrawForStatusChange()
		}
		if v.statusMsg == "" {
			v.drawStatus()
		}
	default:
		if ev.r >= 32 && ev.r < 127 {
			v.cmdBuf += string(ev.r)
			v.drawStatus()
		}
	}
	return false, nil
}
