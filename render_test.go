// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestOpenPDFErrors(t *testing.T) {
	if _, err := OpenPDF("/nonexistent/does-not-exist.pdf"); err == nil {
		t.Fatal("expected error for missing file")
	}

	corrupt := filepath.Join(t.TempDir(), "bad.pdf")
	if err := os.WriteFile(corrupt, []byte("not a pdf"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenPDF(corrupt); err == nil {
		t.Fatal("expected error for corrupt PDF")
	}
}

// writeSyntheticPDF writes a minimal valid N-page PDF to path.
func writeSyntheticPDF(path string, numPages int) error {
	var objs []string
	// 1: Catalog, 2: Pages, 3..3+N-1: Page objects, 3+N: shared Content stream.
	contentObjNum := 3 + numPages
	kids := ""
	for i := 0; i < numPages; i++ {
		kids += fmt.Sprintf("%d 0 R ", 3+i)
	}
	objs = append(objs, "1 0 obj\n<< /Type /Catalog /Pages 2 0 R >>\nendobj\n")
	objs = append(objs, fmt.Sprintf("2 0 obj\n<< /Type /Pages /Kids [%s] /Count %d >>\nendobj\n", kids, numPages))
	for i := 0; i < numPages; i++ {
		objs = append(objs, fmt.Sprintf("%d 0 obj\n<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Contents %d 0 R >>\nendobj\n", 3+i, contentObjNum))
	}
	stream := "0.9 0.9 0.9 rg 50 50 495 742 re f\n"
	objs = append(objs, fmt.Sprintf("%d 0 obj\n<< /Length %d >>\nstream\n%sendstream\nendobj\n", contentObjNum, len(stream), stream))

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	offsets := make([]int, len(objs)+1)
	n, _ := f.WriteString("%PDF-1.4\n")
	pos := n
	for i, obj := range objs {
		offsets[i+1] = pos
		k, err := f.WriteString(obj)
		if err != nil {
			return err
		}
		pos += k
	}
	xrefPos := pos
	fmt.Fprintf(f, "xref\n0 %d\n0000000000 65535 f \n", len(objs)+1)
	for i := 1; i <= len(objs); i++ {
		fmt.Fprintf(f, "%010d 00000 n \n", offsets[i])
	}
	fmt.Fprintf(f, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objs)+1, xrefPos)
	return nil
}

func TestOpenAndRender200PagePDF(t *testing.T) {
	pdfPath := filepath.Join(t.TempDir(), "200pages.pdf")
	if err := writeSyntheticPDF(pdfPath, 200); err != nil {
		t.Fatal(err)
	}
	r, err := OpenPDF(pdfPath)
	if err != nil {
		t.Fatalf("OpenPDF failed: %v", err)
	}
	defer r.Close()

	if r.NumPages() != 200 {
		t.Fatalf("got %d pages, want 200", r.NumPages())
	}
	b, err := r.PageBound(0)
	if err != nil {
		t.Fatalf("PageBound failed: %v", err)
	}
	zoom := FitPageZoom(b, 1200, 800)
	r.Request(0, zoom, 1)
	res := <-r.Results()
	if res.err != nil || res.img == nil {
		t.Fatalf("render failed: err=%v img=%v", res.err, res.img)
	}
}
