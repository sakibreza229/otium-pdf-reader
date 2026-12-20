// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"strconv"
	"strings"
)

func (v *Viewer) execCommand(cmd string, setStatusMsg func(string, bool)) (quit bool, err error) {
	fields := strings.Fields(cmd)
	if len(fields) == 0 {
		return false, nil
	}
	if len(fields) == 1 {
		if n, err := strconv.Atoi(fields[0]); err == nil {
			return false, v.goToPage(n-1, false)
		}
	}

	switch fields[0] {
	case "q", "quit":
		if len(fields) != 1 {
			setStatusMsg("unknown cmd, press h for help", true)
			return false, nil
		}
		return true, nil
	case "h", "help":
		if len(fields) != 1 {
			setStatusMsg("unknown cmd, press h for help", true)
			return false, nil
		}
		v.showCmds = false
		v.showHelp = true
		v.drawHelp()
		return false, nil
	case "c", "cmds", "commands":
		if len(fields) != 1 {
			setStatusMsg("unknown cmd, press h for help", true)
			return false, nil
		}
		v.showHelp = false
		v.showCmds = true
		v.drawCmds()
		return false, nil
	case "status":
		if len(fields) != 1 {
			setStatusMsg("unknown cmd, press h for help", true)
			return false, nil
		}
		v.showStatus = !v.showStatus
		saveStatusVisible(v.showStatus)
		if v.mode == fitPage {
			v.recomputeFitZoom()
			v.requestRender()
			return false, nil
		}
		return false, v.drawCurrent()
	case "neko":
		switch len(fields) {
		case 1:
			v.petEnabled = !v.petEnabled
			if v.petEnabled {
				v.drawPet()
				setStatusMsg("neko on", false)
			} else {
				v.petAwake = false
				v.clearPet()
				setStatusMsg("neko off", false)
			}
		case 2:
			switch fields[1] {
			case "wake":
				v.wakePet()
				setStatusMsg("neko awake", false)
			case "sleep":
				v.sleepPet()
				setStatusMsg("neko sleeping", false)
			case "change":
				skin := v.cyclePetSkin()
				setStatusMsg("neko: "+skin, false)
			default:
				setStatusMsg("unknown cmd, press h for help", true)
			}
		default:
			setStatusMsg("unknown cmd, press h for help", true)
		}
	case "first":
		if len(fields) != 1 {
			setStatusMsg("unknown cmd, press h for help", true)
			return false, nil
		}
		if err := v.goToPage(0, false); err != nil {
			return false, err
		}
		setStatusMsg("first page", false)
	case "last":
		if len(fields) != 1 {
			setStatusMsg("unknown cmd, press h for help", true)
			return false, nil
		}
		if err := v.goToPage(v.renderer.NumPages()-1, false); err != nil {
			return false, err
		}
		setStatusMsg("last page", false)
	case "size":
		if len(fields) != 2 {
			setStatusMsg("unknown cmd, press h for help", true)
			return false, nil
		}
		return false, v.execSizeCommand(fields[1], setStatusMsg)
	case "mode":
		if len(fields) != 2 {
			setStatusMsg("unknown cmd, press h for help", true)
			return false, nil
		}
		return false, v.execModeCommand(fields[1], setStatusMsg)
	default:
		setStatusMsg("unknown cmd, press h for help", true)
	}
	return false, nil
}

func (v *Viewer) execSizeCommand(sub string, setStatusMsg func(string, bool)) error {
	switch sub {
	case "fit":
		v.mode = fitPage
		v.panX, v.panY = 0, 0
		v.recomputeFitZoom()
		v.requestRender()
		setStatusMsg("fit page", false)
	case "width":
		v.mode = fitWidth
		v.panX, v.panY = 0, 0
		v.recomputeFitZoom()
		v.requestRender()
		setStatusMsg("fit width", false)
	case "normal":
		v.mode = fitCustom
		v.setZoom(1.0)
		setStatusMsg("normal 100%", false)
	default:
		setStatusMsg("unknown cmd, press h for help", true)
	}
	return nil
}

func (v *Viewer) execModeCommand(sub string, setStatusMsg func(string, bool)) error {
	switch sub {
	case "inv", "invert":
		v.inverted = !v.inverted
		if err := v.drawCurrent(); err != nil {
			return err
		}
		if v.inverted {
			setStatusMsg("invert on", false)
		} else {
			setStatusMsg("invert off", false)
		}
	case "trans", "transparent":
		v.transparent = !v.transparent || !v.colorTransparency
		v.colorTransparency = v.transparent
		if err := v.drawCurrent(); err != nil {
			return err
		}
		if v.transparent {
			setStatusMsg("transparency on", false)
		} else {
			setStatusMsg("transparency off", false)
		}
	case "mono":
		v.transparent = !v.transparent || v.colorTransparency
		v.colorTransparency = false
		if err := v.drawCurrent(); err != nil {
			return err
		}
		if v.transparent {
			setStatusMsg("mono transparency on", false)
		} else {
			setStatusMsg("transparency off", false)
		}
	case "trim":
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
	default:
		setStatusMsg("unknown cmd, press h for help", true)
	}
	return nil
}
