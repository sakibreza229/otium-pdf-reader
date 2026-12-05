// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"fmt"
	"image"
	"math"
	"sync"

	"github.com/gen2brain/go-fitz"
)

const (
	minZoom        = 0.25
	maxZoom        = 8.0
	maxBitmapBytes = 64 << 20 // 64 MB RGBA cap per rendered page
	baseDPI        = 72.0
)

type renderKey struct {
	page int
	dpi  float64
}

type renderRequest struct {
	page     int
	zoom     float64
	gen      uint64
	prefetch bool
}

type renderResult struct {
	page int
	zoom float64
	gen  uint64
	img  *image.RGBA
	err  error
}

// Renderer wraps fitz.Document and renders pages on a single background worker
// (MuPDF's Document is not safe for concurrent access).
type Renderer struct {
	doc      *fitz.Document
	numPages int
	mu       sync.Mutex // guards doc.Bound and doc.ImageDPI

	reqCh  chan renderRequest
	resCh  chan renderResult
	stopCh chan struct{}

	// 2-page cache: current and optional next page.
	cacheMu sync.Mutex
	cache   map[int]cachedPage
}

type cachedPage struct {
	zoom float64
	img  *image.RGBA
}

// OpenPDF opens a PDF file and validates it has at least one page.
func OpenPDF(path string) (*Renderer, error) {
	// Keep MuPDF's internal store small to bound RSS on large PDFs.
	fitz.MaxStore = 32 << 20

	doc, err := fitz.New(path)
	if err != nil {
		return nil, fmt.Errorf("cannot open %q: %w", path, err)
	}
	n := doc.NumPage()
	if n <= 0 {
		_ = doc.Close()
		return nil, fmt.Errorf("%q has no pages", path)
	}

	r := &Renderer{
		doc:      doc,
		numPages: n,
		reqCh:    make(chan renderRequest, 4),
		resCh:    make(chan renderResult, 4),
		stopCh:   make(chan struct{}),
		cache:    make(map[int]cachedPage, 2),
	}
	go r.worker()
	return r, nil
}

func (r *Renderer) NumPages() int {
	return r.numPages
}

func (r *Renderer) PageBound(page int) (image.Rectangle, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.doc.Bound(page)
}

func (r *Renderer) Close() {
	close(r.stopCh)
	r.mu.Lock()
	_ = r.doc.Close()
	r.mu.Unlock()
}

// Request queues a background render for (page, zoom) tagged with gen.
// If the exact (page, zoom) is already cached, it delivers immediately on resCh.
func (r *Renderer) Request(page int, zoom float64, gen uint64) {
	r.cacheMu.Lock()
	if c, ok := r.cache[page]; ok && math.Abs(c.zoom-zoom) < 1e-4 && c.img != nil {
		r.cacheMu.Unlock()
		r.resCh <- renderResult{page: page, zoom: zoom, gen: gen, img: c.img}
		return
	}
	r.cacheMu.Unlock()

	// Drain any stale queued request so we only render the latest one.
	for {
		select {
		case <-r.reqCh:
		default:
			goto send
		}
	}
send:
	select {
	case r.reqCh <- renderRequest{page: page, zoom: zoom, gen: gen}:
	case <-r.stopCh:
	}
}

// Prefetch renders page into the 2-page cache if not already cached and the queue is idle.
func (r *Renderer) Prefetch(page int, zoom float64) {
	if page < 0 || page >= r.numPages {
		return
	}
	r.cacheMu.Lock()
	if c, ok := r.cache[page]; ok && math.Abs(c.zoom-zoom) < 1e-4 && c.img != nil {
		r.cacheMu.Unlock()
		return
	}
	r.cacheMu.Unlock()

	select {
	case r.reqCh <- renderRequest{page: page, zoom: zoom, prefetch: true}:
	default:
	}
}

func (r *Renderer) Results() <-chan renderResult {
	return r.resCh
}

func (r *Renderer) worker() {
	for {
		select {
		case <-r.stopCh:
			return
		case req := <-r.reqCh:
			// Coalesce if a newer request arrived while we were waiting.
			for len(r.reqCh) > 0 {
				select {
				case newer := <-r.reqCh:
					req = newer
				default:
				}
			}
			r.mu.Lock()
			img, err := r.doc.ImageDPI(req.page, baseDPI*req.zoom)
			r.mu.Unlock()

			if err == nil && img != nil {
				r.putCache(req.page, req.zoom, img)
			}
			if req.prefetch {
				continue
			}
			select {
			case r.resCh <- renderResult{
				page: req.page,
				zoom: req.zoom,
				gen:  req.gen,
				img:  img,
				err:  err,
			}:
			case <-r.stopCh:
				return
			}
		}
	}
}

func (r *Renderer) putCache(page int, zoom float64, img *image.RGBA) {
	r.cacheMu.Lock()
	defer r.cacheMu.Unlock()
	// Keep at most current page and next page.
	for k := range r.cache {
		if k != page && k != page+1 && k != page-1 {
			delete(r.cache, k)
		}
	}
	if len(r.cache) >= 2 {
		for k := range r.cache {
			if k != page {
				delete(r.cache, k)
				break
			}
		}
	}
	r.cache[page] = cachedPage{zoom: zoom, img: img}
}

// ClampZoom clamps zoom to [minZoom, maxZoom] and caps the rendered RGBA bitmap at 64 MB.
func ClampZoom(zoom float64, bound image.Rectangle) float64 {
	if zoom < minZoom {
		zoom = minZoom
	}
	if zoom > maxZoom {
		zoom = maxZoom
	}
	pw, ph := float64(bound.Dx()), float64(bound.Dy())
	if pw > 0 && ph > 0 {
		maxPixels := float64(maxBitmapBytes / 4)
		capZoom := math.Sqrt(maxPixels / (pw * ph))
		if zoom > capZoom {
			zoom = capZoom
		}
		if zoom < minZoom {
			zoom = minZoom
		}
	}
	return zoom
}

// FitPageZoom returns the zoom factor that fits bound inside (availW, availH).
func FitPageZoom(bound image.Rectangle, availW, availH int) float64 {
	pw, ph := float64(bound.Dx()), float64(bound.Dy())
	if pw <= 0 || ph <= 0 || availW <= 0 || availH <= 0 {
		return 1.0
	}
	zx := float64(availW) / pw
	zy := float64(availH) / ph
	return ClampZoom(math.Min(zx, zy), bound)
}

// FitWidthZoom returns the zoom factor that fits bound's width to availW.
func FitWidthZoom(bound image.Rectangle, availW int) float64 {
	pw := float64(bound.Dx())
	if pw <= 0 || availW <= 0 {
		return 1.0
	}
	return ClampZoom(float64(availW)/pw, bound)
}

// ContentBBox returns the bounding box of non-near-white pixels in img, expanded by pad
// and clamped to img.Bounds(). If the image is all near-white, it returns img.Bounds().
func ContentBBox(img *image.RGBA, threshold uint8, pad int) image.Rectangle {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return b
	}

	minX, minY := w, h
	maxX, maxY := -1, -1

	for y := 0; y < h; y++ {
		row := img.Pix[y*img.Stride : y*img.Stride+w*4]
		for x := 0; x < w; x++ {
			i := x * 4
			if row[i] < threshold || row[i+1] < threshold || row[i+2] < threshold {
				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
				if y < minY {
					minY = y
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}

	if maxX < 0 {
		return b
	}

	r := image.Rect(b.Min.X+minX-pad, b.Min.Y+minY-pad, b.Min.X+maxX+1+pad, b.Min.Y+maxY+1+pad)
	return r.Intersect(b)
}
