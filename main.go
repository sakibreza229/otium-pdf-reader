// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"fmt"
	"os"
	"os/signal"

	"golang.org/x/sys/unix"
)

var version = "dev"

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", appName, err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) == 2 && (os.Args[1] == "--help" || os.Args[1] == "-h") {
		printHelp()
		return nil
	}
	if len(os.Args) == 2 && (os.Args[1] == "--version" || os.Args[1] == "-v") {
		printVersion()
		return nil
	}
	if len(os.Args) != 2 {
		return fmt.Errorf("usage: %s <file.pdf> (or --help)", appName)
	}
	pdfPath := os.Args[1]

	renderer, err := OpenPDF(pdfPath)
	if err != nil {
		return err
	}
	defer renderer.Close()

	if env := detectTerminal(os.Getenv); env != envKitty {
		if !warnAndWait(env) {
			return nil
		}
	}

	t, err := OpenTerm()
	if err != nil {
		return err
	}
	defer t.Restore()

	sigCh := make(chan os.Signal, 2)
	signal.Notify(sigCh, unix.SIGINT, unix.SIGTERM)
	defer signal.Stop(sigCh)

	go func() {
		<-sigCh
		t.Restore()
		os.Exit(0)
	}()

	if !t.SupportsKittyGraphics() {
		return fmt.Errorf("terminal does not support the Kitty graphics protocol. If you are using Kitty, try updating to a recent version.")
	}

	t.indexedGraphics = t.SupportsKittyIndexedGraphics()

	if err := t.QuerySize(); err != nil {
		return err
	}

	v, err := NewViewer(t, renderer, pdfPath)
	if err != nil {
		return err
	}
	return v.Run()
}

func printHelp() {
	lines, _ := buildHelpLines(80, false)
	for _, line := range lines {
		fmt.Println(line)
	}
}

func printVersion() {
	fmt.Printf("%s %s\n%s\nLicense %s\n", appName, version, copyrightLine, licenseID)
}
