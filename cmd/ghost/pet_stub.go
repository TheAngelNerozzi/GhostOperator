//go:build !windows

package main

import (
	"errors"
	"fmt"
	"os"
)

func run() error { return errors.New("GhostOperator is a Windows-only desktop pet (user32/gdi32)") }

// cliNotify prints --unlock results on non-Windows dev builds.
func cliNotify(ok bool, text string) { fmt.Println(text) }

// machineGUID mirrors the Windows fingerprint on dev builds: the hostname.
func machineGUID() string {
	h, _ := os.Hostname()
	return h
}
