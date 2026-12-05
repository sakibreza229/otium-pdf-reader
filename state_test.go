// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStateFilePath(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_STATE_HOME", tmp)

	p1 := stateFilePath("/tmp/a.pdf")
	p2 := stateFilePath("/tmp/b.pdf")
	if p1 == "" || p2 == "" || p1 == p2 {
		t.Fatalf("expected distinct non-empty paths, got %q and %q", p1, p2)
	}
	wantDir := filepath.Join(tmp, pkgID)
	if filepath.Dir(p1) != wantDir {
		t.Fatalf("got dir %q, want %q", filepath.Dir(p1), wantDir)
	}
}

func TestParsePageState(t *testing.T) {
	if got := parsePageState([]byte("42\n"), 100); got != 42 {
		t.Fatalf("got %d, want 42", got)
	}
	if got := parsePageState([]byte("999\n"), 10); got != 9 {
		t.Fatalf("clamp high: got %d, want 9", got)
	}
	if got := parsePageState([]byte("-5\n"), 10); got != 0 {
		t.Fatalf("clamp low: got %d, want 0", got)
	}
	if got := parsePageState([]byte("garbage"), 10); got != 0 {
		t.Fatalf("invalid: got %d, want 0", got)
	}
}

func TestSaveAndLoadLastPage(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_STATE_HOME", tmp)

	pdf := filepath.Join(tmp, "doc.pdf")
	saveLastPage(pdf, 7)
	if got := loadLastPage(pdf, 20); got != 7 {
		t.Fatalf("got %d, want 7", got)
	}

	// Unwritable state dir must fail silently.
	ro := filepath.Join(tmp, "ro")
	if err := os.WriteFile(ro, []byte("file"), 0644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_STATE_HOME", ro)
	saveLastPage(pdf, 3)
	if got := loadLastPage(pdf, 20); got != 0 {
		t.Fatalf("unwritable fallback: got %d, want 0", got)
	}
}

func TestParseStatusState(t *testing.T) {
	if !parseStatusState([]byte("1\n")) {
		t.Fatal("expected 1 to be true")
	}
	if parseStatusState([]byte("0\n")) {
		t.Fatal("expected 0 to be false")
	}
	if parseStatusState([]byte("false")) {
		t.Fatal("expected false to be false")
	}
	if !parseStatusState([]byte("garbage")) {
		t.Fatal("expected unknown value to default to true")
	}
}

func TestSaveAndLoadStatusVisible(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_STATE_HOME", tmp)

	if !loadStatusVisible() {
		t.Fatal("expected default to be true")
	}
	saveStatusVisible(false)
	if loadStatusVisible() {
		t.Fatal("expected false after saving false")
	}
	saveStatusVisible(true)
	if !loadStatusVisible() {
		t.Fatal("expected true after saving true")
	}
}
