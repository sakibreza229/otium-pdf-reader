// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func stateDir() string {
	base := os.Getenv("XDG_STATE_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil || home == "" {
			return ""
		}
		base = filepath.Join(home, ".local", "state")
	}
	return filepath.Join(base, pkgID)
}

func stateFilePath(absPath string) string {
	dir := stateDir()
	if dir == "" || absPath == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(absPath))
	return filepath.Join(dir, hex.EncodeToString(sum[:]))
}

func parsePageState(data []byte, numPages int) int {
	p, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil || p < 0 || numPages <= 0 {
		return 0
	}
	if p >= numPages {
		return numPages - 1
	}
	return p
}

// loadLastPage returns the saved 0-based page for pdfPath, or 0 on any error.
func loadLastPage(pdfPath string, numPages int) int {
	abs, err := filepath.Abs(pdfPath)
	if err != nil {
		return 0
	}
	p := stateFilePath(abs)
	if p == "" {
		return 0
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return 0
	}
	return parsePageState(data, numPages)
}

// saveLastPage persists the 0-based page for pdfPath. Errors are ignored silently.
func saveLastPage(pdfPath string, page int) {
	abs, err := filepath.Abs(pdfPath)
	if err != nil {
		return
	}
	p := stateFilePath(abs)
	if p == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		return
	}
	_ = os.WriteFile(p, []byte(strconv.Itoa(page)+"\n"), 0644)
}

func statusStatePath() string {
	dir := stateDir()
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, "status")
}

func parseStatusState(data []byte) bool {
	s := strings.TrimSpace(string(data))
	return s != "0" && !strings.EqualFold(s, "false")
}

// loadStatusVisible returns the saved status-line preference, defaulting to true.
func loadStatusVisible() bool {
	p := statusStatePath()
	if p == "" {
		return true
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return true
	}
	return parseStatusState(data)
}

// saveStatusVisible persists the status-line preference. Errors are ignored silently.
func saveStatusVisible(visible bool) {
	p := statusStatePath()
	if p == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		return
	}
	val := "0\n"
	if visible {
		val = "1\n"
	}
	_ = os.WriteFile(p, []byte(val), 0644)
}
