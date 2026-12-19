// SPDX-License-Identifier: AGPL-3.0-or-later

package main

type keyCode int

const (
	keyRune keyCode = iota
	keyUp
	keyDown
	keyLeft
	keyRight
	keyPageUp
	keyPageDown
)

type keyEvent struct {
	code keyCode
	r    byte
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
			}
		}
		out = append(out, keyEvent{code: keyRune, r: b})
	}
	return out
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

func (v *Viewer) handleKey(ev keyEvent, setStatusMsg func(string)) (quit bool, err error) {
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
		if v.showHelp {
			return false, nil
		}
		return false, v.goToPage(v.page-1, false)
	case keyPageDown:
		if v.showHelp {
			return false, nil
		}
		return false, v.goToPage(v.page+1, false)
	case keyUp:
		if v.showHelp {
			return false, nil
		}
		return false, v.pan(0, -stepY)
	case keyDown:
		if v.showHelp {
			return false, nil
		}
		return false, v.pan(0, stepY)
	case keyLeft:
		if v.showHelp {
			return false, nil
		}
		return false, v.pan(-stepX, 0)
	case keyRight:
		if v.showHelp {
			return false, nil
		}
		return false, v.pan(stepX, 0)
	case keyRune:
		switch ev.r {
		case 'q', 3:
			return true, nil
		case 'h':
			v.showHelp = !v.showHelp
			if v.showHelp {
				v.drawHelp()
			} else {
				return false, v.drawCurrentClearRows(true)
			}
			return false, nil
		case 0x1b:
			if v.showHelp {
				v.showHelp = false
				return false, v.drawCurrentClearRows(true)
			}
			return false, nil
		}
		if v.showHelp {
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
			setStatusMsg("fit page")
		case 'w':
			if v.mode == fitWidth {
				v.mode = fitPage
				setStatusMsg("fit page")
			} else {
				v.mode = fitWidth
				setStatusMsg("fit width")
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
				setStatusMsg("invert on")
			} else {
				setStatusMsg("invert off")
			}
		case 't':
			v.transparent = !v.transparent || !v.colorTransparency
			v.colorTransparency = v.transparent
			if err := v.drawCurrent(); err != nil {
				return false, err
			}
			if v.transparent {
				setStatusMsg("transparency on")
			} else {
				setStatusMsg("transparency off")
			}
		case 'T':
			v.transparent = !v.transparent || v.colorTransparency
			v.colorTransparency = false
			if err := v.drawCurrent(); err != nil {
				return false, err
			}
			if v.transparent {
				setStatusMsg("mono transparency on")
			} else {
				setStatusMsg("transparency off")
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
				setStatusMsg("trim margins on")
			} else {
				setStatusMsg("trim margins off")
			}
		case 's':
			v.showStatus = !v.showStatus
			saveStatusVisible(v.showStatus)
			if v.mode == fitCustom {
				return false, v.drawCurrent()
			}
			v.recomputeFitZoom()
			v.requestRender()
		case 'o':
			v.petEnabled = !v.petEnabled
			if v.petEnabled {
				v.drawPet()
				setStatusMsg("neko on")
			} else {
				v.clearPet()
				setStatusMsg("neko off")
			}
		case 'n', ' ':
			return false, v.goToPage(v.page+1, false)
		case 'p':
			return false, v.goToPage(v.page-1, false)
		case 'g':
			if err := v.goToPage(0, false); err != nil {
				return false, err
			}
			setStatusMsg("first page")
		case 'G':
			if err := v.goToPage(v.renderer.NumPages()-1, false); err != nil {
				return false, err
			}
			setStatusMsg("last page")
		default:
			setStatusMsg("unknown key, press h for help")
		}
	}
	return false, nil
}
