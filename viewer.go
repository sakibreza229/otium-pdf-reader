// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"bytes"
	"fmt"
	"image"
	"math"
	"os"
	"os/signal"
	"path/filepath"
	"time"

	"golang.org/x/sys/unix"
)

type fitMode int

const (
	fitPage fitMode = iota
	fitWidth
	fitCustom
)

// Viewer holds the document, terminal, and viewport state.
type Viewer struct {
	term     *Term
	renderer *Renderer
	pdfPath  string
	filename string

	page              int
	mode              fitMode
	zoom              float64
	panX              int
	panY              int
	gen               uint64
	bound             image.Rectangle
	curImg            *image.RGBA
	curZoom           float64
	activeID          int
	txImg             *image.RGBA
	txInverted        bool
	txFormat          int
	txTrim            bool
	showHelp          bool
	showCmds          bool
	showStatus        bool
	statusMsg         string
	statusErr         bool
	cmdMode           bool
	cmdBuf            string
	petEnabled        bool
	petAwake          bool
	petSkin           int
	petState          petState
	petTicks          int
	petLastID         int
	petTransmitted    bool
	petFrames         [petFrameCount][]byte
	inverted          bool
	transparent       bool
	colorTransparency bool
	trim              bool
	trimBoxes         map[int]image.Rectangle
	lastEdgeTurn      time.Time
}

const edgeTurnCooldown = 220 * time.Millisecond

func canEdgeTurn(lastTurn, now time.Time, cooldown time.Duration) bool {
	return lastTurn.IsZero() || now.Sub(lastTurn) >= cooldown
}

func NewViewer(t *Term, r *Renderer, path string) (*Viewer, error) {
	v := &Viewer{
		term:       t,
		renderer:   r,
		pdfPath:    path,
		filename:   filepath.Base(path),
		page:       loadLastPage(path, r.NumPages()),
		mode:       fitPage,
		showStatus: loadStatusVisible(),
		trimBoxes:  make(map[int]image.Rectangle),
	}
	if v.page > 0 {
		v.statusMsg = fmt.Sprintf("resumed at page %d", v.page+1)
	}
	if err := v.loadPageBound(); err != nil {
		return nil, err
	}
	v.recomputeFitZoom()
	return v, nil
}

func (v *Viewer) loadPageBound() error {
	b, err := v.renderer.PageBound(v.page)
	if err != nil {
		return err
	}
	v.bound = b
	return nil
}

func (v *Viewer) activeBound() image.Rectangle {
	if v.trim {
		if tb, ok := v.trimBoxes[v.page]; ok {
			return tb
		}
	}
	return v.bound
}

func (v *Viewer) ensureTrimBox() {
	if _, ok := v.trimBoxes[v.page]; ok || v.curImg == nil || v.curZoom <= 0 {
		return
	}
	pxBox := ContentBBox(v.curImg, 245, 8)
	b := v.curImg.Bounds()
	// Convert pixel box back to PDF point coordinates relative to v.bound.
	minX := v.bound.Min.X + int(math.Floor(float64(pxBox.Min.X-b.Min.X)/v.curZoom))
	minY := v.bound.Min.Y + int(math.Floor(float64(pxBox.Min.Y-b.Min.Y)/v.curZoom))
	maxX := v.bound.Min.X + int(math.Ceil(float64(pxBox.Max.X-b.Min.X)/v.curZoom))
	maxY := v.bound.Min.Y + int(math.Ceil(float64(pxBox.Max.Y-b.Min.Y)/v.curZoom))
	tb := image.Rect(minX, minY, maxX, maxY).Intersect(v.bound)
	if tb.Dx() > 0 && tb.Dy() > 0 {
		v.trimBoxes[v.page] = tb
	}
}

func (v *Viewer) availHeightPx() int {
	reserved := 0
	if v.statusVisible() {
		reserved = 2 // 1 gap row + 1 status bar row
	}
	return v.term.AvailableHeightPx(reserved)
}

func (v *Viewer) redrawForStatusChange() error {
	if v.mode == fitPage {
		v.recomputeFitZoom()
		v.requestRender()
		v.drawStatus()
		return nil
	}
	return v.drawCurrent()
}

func (v *Viewer) recomputeFitZoom() {
	b := v.activeBound()
	switch v.mode {
	case fitPage:
		v.zoom = FitPageZoom(b, v.term.WidthPx, v.availHeightPx())
	case fitWidth:
		v.zoom = FitWidthZoom(b, v.term.WidthPx)
	default:
		v.zoom = ClampZoom(v.zoom, v.bound)
	}
}

func (v *Viewer) requestRender() {
	v.gen++
	v.renderer.Request(v.page, v.zoom, v.gen)
}

func (v *Viewer) viewBounds() image.Rectangle {
	imgB := v.curImg.Bounds()
	if !v.trim || v.curZoom <= 0 {
		return imgB
	}
	tb, ok := v.trimBoxes[v.page]
	if !ok {
		return imgB
	}
	x0 := imgB.Min.X + int(math.Round(float64(tb.Min.X-v.bound.Min.X)*v.curZoom))
	y0 := imgB.Min.Y + int(math.Round(float64(tb.Min.Y-v.bound.Min.Y)*v.curZoom))
	x1 := imgB.Min.X + int(math.Round(float64(tb.Max.X-v.bound.Min.X)*v.curZoom))
	y1 := imgB.Min.Y + int(math.Round(float64(tb.Max.Y-v.bound.Min.Y)*v.curZoom))
	sub := image.Rect(x0, y0, x1, y1).Intersect(imgB)
	if sub.Dx() <= 0 || sub.Dy() <= 0 {
		return imgB
	}
	return sub
}

// pagePixelFormat chooses indexed transparency when supported, while retaining
// the original full-color and manual inversion paths.
func (v *Viewer) pagePixelFormat() int {
	if !v.transparent {
		return 24
	}
	if v.term.indexedGraphics && !v.colorTransparency && !v.inverted {
		return 16
	}
	return 32
}

func (v *Viewer) drawCurrent() error {
	return v.drawCurrentClearRows(false)
}

func (v *Viewer) drawCurrentClearRows(clearTextRows bool) error {
	if v.curImg == nil {
		return nil
	}
	availW := v.term.WidthPx
	availH := v.availHeightPx()

	imgB := v.viewBounds()
	imgW, imgH := imgB.Dx(), imgB.Dy()

	cropW := availW
	if imgW < cropW {
		cropW = imgW
	}
	cropH := availH
	if imgH < cropH {
		cropH = imgH
	}

	v.panX, v.panY = ClampPan(v.panX, v.panY, imgW, imgH, availW, availH)

	// Center image in terminal cells when smaller than the viewport.
	cellW := v.term.WidthPx / v.term.Cols
	if cellW < 1 {
		cellW = 1
	}
	cellH := v.term.HeightPx / v.term.Rows
	if cellH < 1 {
		cellH = 1
	}
	col := 1
	if cropW < availW {
		col += (availW - cropW) / 2 / cellW
	}
	row := 1
	if cropH < availH {
		row += (availH - cropH) / 2 / cellH
	}

	format := v.pagePixelFormat()
	needTransmit := v.activeID == 0 ||
		v.txImg != v.curImg ||
		v.txInverted != v.inverted ||
		v.txFormat != format ||
		v.txTrim != v.trim

	var oldID int
	if needTransmit {
		nextID := 1
		if v.activeID == 1 {
			nextID = 2
		}
		var pix []byte
		var tw, th int
		switch format {
		case 16:
			pix, tw, th = ExtractIndexedCrop(v.curImg, imgB)
		case 32:
			pix, tw, th = ExtractRGBACrop(v.curImg, imgB, v.inverted)
		default:
			pix, tw, th = ExtractRGBCrop(v.curImg, imgB)
			if v.inverted && tw > 0 && th > 0 {
				InvertRGB(pix)
			}
		}
		if tw <= 0 || th <= 0 {
			return nil
		}
		if err := writeKittyPixels(os.Stdout, nextID, pix, tw, th, format); err != nil {
			return err
		}
		oldID = v.activeID
		v.activeID = nextID
		v.txImg = v.curImg
		v.txInverted = v.inverted
		v.txFormat = format
		v.txTrim = v.trim
	}

	var buf bytes.Buffer
	buf.WriteString("\x1b[?2026h")
	if clearTextRows {
		for r := 1; r <= v.term.Rows; r++ {
			fmt.Fprintf(&buf, "\x1b[%d;1H\x1b[2K", r)
		}
	} else if !v.showStatus {
		fmt.Fprintf(&buf, "\x1b[%d;1H\x1b[2K", v.term.Rows)
	}
	fmt.Fprintf(&buf, "\x1b[%d;%dH", row, col)
	_ = PlaceKittyImage(&buf, v.activeID, v.panX, v.panY, cropW, cropH)
	if oldID != 0 {
		_ = DeleteImageID(&buf, oldID)
	}
	v.writeStatus(&buf)
	buf.WriteString("\x1b[?2026l")
	_, err := os.Stdout.Write(buf.Bytes())
	if err == nil && v.petEnabled {
		if v.petAwake && v.atBottomOfLastPage(cropH, imgH) {
			v.petAwake = false
		}
		v.drawPet()
	}
	return err
}

// ClampPan clamps (panX, panY) so the viewport stays within [0, imgW-viewW] x [0, imgH-viewH].
func ClampPan(panX, panY, imgW, imgH, viewW, viewH int) (int, int) {
	maxX := imgW - viewW
	if maxX < 0 {
		maxX = 0
	}
	maxY := imgH - viewH
	if maxY < 0 {
		maxY = 0
	}
	if panX < 0 {
		panX = 0
	} else if panX > maxX {
		panX = maxX
	}
	if panY < 0 {
		panY = 0
	} else if panY > maxY {
		panY = maxY
	}
	return panX, panY
}

func (v *Viewer) setZoom(newZoom float64) {
	oldZoom := v.zoom
	newZoom = ClampZoom(newZoom, v.bound)
	if math.Abs(newZoom-oldZoom) < 1e-4 {
		return
	}
	v.mode = fitCustom
	v.zoom = newZoom
	if oldZoom > 0 {
		scale := newZoom / oldZoom
		availW := v.term.WidthPx
		availH := v.availHeightPx()
		v.panX = int(math.Round(float64(v.panX+availW/2)*scale)) - availW/2
		v.panY = int(math.Round(float64(v.panY+availH/2)*scale)) - availH/2
		if v.panX < 0 {
			v.panX = 0
		}
		if v.panY < 0 {
			v.panY = 0
		}
	}
	v.requestRender()
}

func (v *Viewer) pan(dx, dy int) error {
	if v.curImg == nil {
		return nil
	}
	imgB := v.viewBounds()
	availW := v.term.WidthPx
	availH := v.availHeightPx()

	newX, newY := ClampPan(v.panX+dx, v.panY+dy, imgB.Dx(), imgB.Dy(), availW, availH)
	if newX == v.panX && newY == v.panY {
		now := time.Now()
		if !canEdgeTurn(v.lastEdgeTurn, now, edgeTurnCooldown) {
			return nil
		}
		// At bottom edge panning down -> next page top.
		if dy > 0 && v.page+1 < v.renderer.NumPages() {
			v.lastEdgeTurn = now
			return v.goToPage(v.page+1, false)
		}
		// At top edge panning up -> previous page bottom.
		if dy < 0 && v.page > 0 {
			v.lastEdgeTurn = now
			return v.goToPage(v.page-1, true)
		}
		return nil
	}
	v.panX = newX
	v.panY = newY
	return v.drawCurrent()
}

func (v *Viewer) goToPage(page int, toBottom bool) error {
	if page < 0 {
		page = 0
	}
	if page >= v.renderer.NumPages() {
		page = v.renderer.NumPages() - 1
	}
	if page == v.page && v.curImg != nil {
		return nil
	}
	v.page = page
	v.panX = 0
	if toBottom {
		v.panY = math.MaxInt32
	} else {
		v.panY = 0
	}
	if err := v.loadPageBound(); err != nil {
		return err
	}
	v.recomputeFitZoom()
	v.requestRender()
	saveLastPage(v.pdfPath, v.page)
	return nil
}

// Run starts the input and render event loop.
func (v *Viewer) Run() error {
	defer func() {
		saveLastPage(v.pdfPath, v.page)
	}()
	v.drawStatus()
	v.requestRender()

	winchCh := make(chan os.Signal, 4)
	signal.Notify(winchCh, unix.SIGWINCH)
	defer signal.Stop(winchCh)

	keyCh := make(chan keyEvent, 32)
	errCh := make(chan error, 1)

	go func() {
		buf := make([]byte, 64)
		for {
			n, err := unix.Read(v.term.Fd(), buf)
			if err != nil {
				if err == unix.EINTR {
					continue
				}
				errCh <- err
				return
			}
			for _, ev := range parseKeys(buf[:n]) {
				keyCh <- ev
			}
		}
	}()

	var msgTimer *time.Timer
	var msgTimerCh <-chan time.Time
	clearStatusMsg := func() {
		if v.statusMsg == "" {
			return
		}
		wasErr := v.statusErr
		v.statusMsg = ""
		v.statusErr = false
		if msgTimer != nil {
			msgTimer.Stop()
			msgTimerCh = nil
		}
		if v.showStatus {
			v.drawStatus()
		} else if wasErr {
			_ = v.redrawForStatusChange()
		}
	}
	setStatusMsg := func(msg string, isErr bool) {
		if !isErr && !v.showStatus {
			return
		}
		wasVisible := v.statusVisible()
		v.statusMsg = msg
		v.statusErr = isErr
		if msgTimer != nil {
			msgTimer.Stop()
		}
		timeout := statusMsgTimeout
		if isErr {
			timeout = statusErrTimeout
		}
		msgTimer = time.NewTimer(timeout)
		msgTimerCh = msgTimer.C
		if !wasVisible && v.statusVisible() {
			_ = v.redrawForStatusChange()
		} else {
			v.drawStatus()
		}
	}
	if v.statusMsg != "" {
		msgTimer = time.NewTimer(statusMsgTimeout)
		msgTimerCh = msgTimer.C
	}
	defer func() {
		if msgTimer != nil {
			msgTimer.Stop()
		}
	}()

	petTicker := time.NewTicker(petFramePeriod)
	defer petTicker.Stop()

	for {
		select {
		case <-petTicker.C:
			if v.petEnabled && !v.showHelp && !v.showCmds {
				v.stepPet()
				v.drawPet()
			}
		case <-msgTimerCh:
			msgTimerCh = nil
			wasErr := v.statusErr
			v.statusMsg = ""
			v.statusErr = false
			if v.showStatus {
				v.drawStatus()
			} else if wasErr {
				_ = v.redrawForStatusChange()
			}
		case err := <-errCh:
			return err
		case <-winchCh:
			// Coalesce rapid resize events.
			for len(winchCh) > 0 {
				<-winchCh
			}
			if err := v.term.QuerySize(); err != nil {
				continue
			}
			if v.showHelp {
				v.recomputeFitZoom()
				v.drawHelp()
				if v.mode != fitCustom {
					v.requestRender()
				}
			} else if v.showCmds {
				v.recomputeFitZoom()
				v.drawCmds()
				if v.mode != fitCustom {
					v.requestRender()
				}
			} else if v.mode == fitCustom {
				if err := v.drawCurrent(); err != nil {
					return err
				}
			} else {
				v.recomputeFitZoom()
				v.requestRender()
			}
		case res := <-v.renderer.Results():
			if res.gen != v.gen {
				continue // stale render
			}
			if res.err != nil {
				return res.err
			}
			v.curImg = res.img
			v.curZoom = res.zoom
			if v.trim {
				if _, ok := v.trimBoxes[v.page]; !ok {
					v.ensureTrimBox()
					if v.mode != fitCustom {
						oldZ := v.zoom
						v.recomputeFitZoom()
						if math.Abs(v.zoom-oldZ) > 0.02 {
							v.requestRender()
							continue
						}
					}
				}
			}
			if !v.showHelp && !v.showCmds {
				if err := v.drawCurrent(); err != nil {
					return err
				}
			}
			// Drop any residual Up/Down burst queued while rendering an edge-turn page.
			if !v.lastEdgeTurn.IsZero() && time.Since(v.lastEdgeTurn) < edgeTurnCooldown {
				drainVerticalKeys(keyCh)
			}
			// Prefetch next page at current zoom if in fit mode or custom.
			if v.page+1 < v.renderer.NumPages() && v.mode == fitCustom {
				v.renderer.Prefetch(v.page+1, v.zoom)
			}
		case ev := <-keyCh:
			clearStatusMsg()
			quit, err := v.handleKey(ev, setStatusMsg)
			if err != nil {
				return err
			}
			if quit {
				return nil
			}
		}
	}
}
