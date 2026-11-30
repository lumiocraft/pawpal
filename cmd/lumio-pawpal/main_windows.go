//go:build windows

package main

import "github.com/lumiocraft/lumio-pawpal/internal/overlay"

func runOverlay(version string, opts options) error {
	return overlay.Run(version, overlay.Options{Scale: opts.Scale, Char: opts.Char})
}

func selftestOverlay() error { return overlay.SelfTest() }
