// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"bytes"
	"fmt"
	"os"
	"strconv"
	"sync"
	"time"

	"golang.org/x/sys/unix"
	"golang.org/x/term"
)

type termEnv int

const (
	envKitty termEnv = iota
	envMultiplexer
	envOther
)

func detectTerminal(getenv func(string) string) termEnv {
	if getenv("TMUX") != "" || getenv("STY") != "" {
		return envMultiplexer
	}
	if getenv("KITTY_WINDOW_ID") != "" || getenv("TERM") == "xterm-kitty" {
		return envKitty
	}
	return envOther
}

// warnAndWait prints a compatibility warning to stderr before entering the
// alternate screen and waits for a single keypress. Returns false on q / Ctrl+C.
func warnAndWait(env termEnv) bool {
	switch env {
	case envOther:
		fmt.Fprintf(os.Stderr,
			"%s is built and tested only for the Kitty terminal.\n\n"+
				"Other terminals are untested and unsupported. The PDF may render\n"+
				"incorrectly or the display may break.\n\n"+
				"Press any key to continue, or q to quit.", appName)
	case envMultiplexer:
		fmt.Fprintf(os.Stderr,
			"%s is built for the Kitty terminal and does not support tmux or screen.\n"+
				"Graphics usually do not pass through tmux or screen, and the display may break.\n\n"+
				"Press any key to continue, or q to quit.", appName)
	default:
		return true
	}

	fd := int(os.Stdin.Fd())
	var ttyFile *os.File
	if !term.IsTerminal(fd) {
		f, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
		if err != nil {
			fmt.Fprintln(os.Stderr)
			return false
		}
		ttyFile = f
		fd = int(f.Fd())
		defer ttyFile.Close()
	}

	origState, err := term.MakeRaw(fd)
	if err != nil {
		fmt.Fprintln(os.Stderr)
		return false
	}

	buf := make([]byte, 16)
	var n int
	for {
		n, err = unix.Read(fd, buf)
		if err == unix.EINTR {
			continue
		}
		break
	}
	_ = term.Restore(fd, origState)
	fmt.Fprintln(os.Stderr)

	if err != nil || n == 0 || buf[0] == 'q' || buf[0] == 3 {
		return false
	}
	return true
}

// Term manages raw mode, alternate screen, cursor visibility, and terminal size.
type Term struct {
	fd          int
	ttyFile     *os.File
	origState   *term.State
	inAltScreen bool
	restoreOnce sync.Once

	indexedGraphics bool // supports Kitty indexed color formats (f=8 and f=16)

	Cols     int
	Rows     int
	WidthPx  int
	HeightPx int
}

// OpenTerm opens the controlling terminal and enters raw mode + alternate screen.
func OpenTerm() (*Term, error) {
	fd := int(os.Stdin.Fd())
	var ttyFile *os.File
	if !term.IsTerminal(fd) {
		f, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
		if err != nil {
			return nil, fmt.Errorf("not a terminal and cannot open /dev/tty: %w", err)
		}
		ttyFile = f
		fd = int(f.Fd())
	}

	origState, err := term.MakeRaw(fd)
	if err != nil {
		if ttyFile != nil {
			ttyFile.Close()
		}
		return nil, fmt.Errorf("failed to enter raw mode: %w", err)
	}

	t := &Term{
		fd:        fd,
		ttyFile:   ttyFile,
		origState: origState,
	}

	// Enter alternate screen, hide text cursor, use default arrow pointer, and enable SGR mouse wheel.
	os.Stdout.WriteString("\x1b[?1049h\x1b[?25l\x1b]22;default\x1b\\\x1b[?1000h\x1b[?1006h")
	t.inAltScreen = true

	return t, nil
}

// Restore returns the terminal to its original state. Safe to call multiple times.
func (t *Term) Restore() {
	t.restoreOnce.Do(func() {
		if t.inAltScreen {
			// Disable mouse tracking, delete any Kitty images, reset pointer shape, show cursor, leave alternate screen.
			os.Stdout.WriteString("\x1b[?1006l\x1b[?1000l\x1b_Ga=d,d=A\x1b\\\x1b]22;\x1b\\\x1b[?25h\x1b[?1049l")
			t.inAltScreen = false
		}
		if t.origState != nil {
			_ = term.Restore(t.fd, t.origState)
		}
		if t.ttyFile != nil {
			_ = t.ttyFile.Close()
		}
	})
}

// Fd returns the terminal file descriptor used for reading input.
func (t *Term) Fd() int {
	return t.fd
}

// QuerySize updates Cols, Rows, WidthPx, and HeightPx using TIOCGWINSZ,
// falling back to CSI 14 t if pixel dimensions are zero.
func (t *Term) QuerySize() error {
	ws, err := unix.IoctlGetWinsize(t.fd, unix.TIOCGWINSZ)
	if err != nil {
		return fmt.Errorf("TIOCGWINSZ failed: %w", err)
	}
	t.Cols = int(ws.Col)
	t.Rows = int(ws.Row)
	t.WidthPx = int(ws.Xpixel)
	t.HeightPx = int(ws.Ypixel)

	if t.Cols <= 0 {
		t.Cols = 80
	}
	if t.Rows <= 0 {
		t.Rows = 24
	}

	if t.WidthPx == 0 || t.HeightPx == 0 {
		w, h, ok := t.queryPixelSizeCSI14()
		if ok {
			t.WidthPx = w
			t.HeightPx = h
		}
	}
	if t.WidthPx <= 0 || t.HeightPx <= 0 {
		return fmt.Errorf("terminal reported zero pixel size (%dx%d)", t.WidthPx, t.HeightPx)
	}
	return nil
}

// AvailableHeightPx returns the pixel height excluding reservedRows bottom rows.
func (t *Term) AvailableHeightPx(reservedRows int) int {
	if reservedRows <= 0 || t.Rows <= reservedRows {
		return t.HeightPx
	}
	cellH := t.HeightPx / t.Rows
	if cellH < 1 {
		cellH = 1
	}
	avail := t.HeightPx - reservedRows*cellH
	if avail < 1 {
		return 1
	}
	return avail
}

// SupportsKittyGraphics probes the terminal using Kitty graphics query (a=q)
// followed by a DA1 sentinel (\x1b[c) so unsupported terminals fail fast.
func (t *Term) SupportsKittyGraphics() bool {
	return t.supportsKittyFormat(31, 24, "AAAA")
}

// SupportsKittyIndexedGraphics checks for indexed color support as specified
// by the Kitty graphics protocol (query f=8 before using f=16).
func (t *Term) SupportsKittyIndexedGraphics() bool {
	return t.supportsKittyFormat(32, 8, "AA==")
}

func (t *Term) supportsKittyFormat(id, format int, payload string) bool {
	fmt.Fprintf(os.Stdout, "\x1b_Gi=%d,s=1,v=1,a=q,t=d,f=%d;%s\x1b\\\x1b[c", id, format, payload)

	buf := make([]byte, 0, 256)
	tmp := make([]byte, 128)
	deadline := time.Now().Add(250 * time.Millisecond)

	for time.Now().Before(deadline) {
		rem := time.Until(deadline)
		ms := int(rem.Milliseconds())
		if ms < 1 {
			ms = 1
		}
		if !t.pollRead(ms) {
			break
		}
		n, err := unix.Read(t.fd, tmp)
		if n > 0 {
			buf = append(buf, tmp[:n]...)
			// If we got the DA1 terminator ('c' after \x1b[?), both responses arrived (or only DA1 did).
			if bytes.Contains(buf, []byte("\x1b[?")) && bytes.IndexByte(buf[bytes.Index(buf, []byte("\x1b[?")):], 'c') >= 0 {
				break
			}
		}
		if err != nil {
			break
		}
	}

	return bytes.Contains(buf, []byte(fmt.Sprintf("\x1b_Gi=%d;OK\x1b\\", id)))
}

// queryPixelSizeCSI14 sends CSI 14 t and parses \x1b[4;<height>;<width>t.
func (t *Term) queryPixelSizeCSI14() (width, height int, ok bool) {
	os.Stdout.WriteString("\x1b[14t")

	buf := make([]byte, 0, 64)
	tmp := make([]byte, 64)
	deadline := time.Now().Add(150 * time.Millisecond)

	for time.Now().Before(deadline) {
		rem := time.Until(deadline)
		ms := int(rem.Milliseconds())
		if ms < 1 {
			ms = 1
		}
		if !t.pollRead(ms) {
			break
		}
		n, err := unix.Read(t.fd, tmp)
		if n > 0 {
			buf = append(buf, tmp[:n]...)
			if bytes.Contains(buf, []byte("t")) {
				break
			}
		}
		if err != nil {
			break
		}
	}

	start := bytes.Index(buf, []byte("\x1b[4;"))
	if start < 0 {
		return 0, 0, false
	}
	rest := buf[start+4:]
	end := bytes.IndexByte(rest, 't')
	if end < 0 {
		return 0, 0, false
	}
	parts := bytes.Split(rest[:end], []byte(";"))
	if len(parts) != 2 {
		return 0, 0, false
	}
	h, err1 := strconv.Atoi(string(parts[0]))
	w, err2 := strconv.Atoi(string(parts[1]))
	if err1 != nil || err2 != nil || w <= 0 || h <= 0 {
		return 0, 0, false
	}
	return w, h, true
}

func (t *Term) pollRead(timeoutMs int) bool {
	fds := []unix.PollFd{{Fd: int32(t.fd), Events: unix.POLLIN}}
	for {
		n, err := unix.Poll(fds, timeoutMs)
		if err == unix.EINTR {
			continue
		}
		return err == nil && n > 0 && (fds[0].Revents&unix.POLLIN) != 0
	}
}
