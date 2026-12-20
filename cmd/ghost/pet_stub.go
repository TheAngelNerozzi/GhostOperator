//go:build !windows

package main

import (
	"errors"
	"fmt"
)

func run() error { return errors.New("GhostOperator is a Windows-only desktop pet (user32/gdi32)") }

// cliNotify prints --unlock results on non-Windows dev builds.
func cliNotify(ok bool, text string) { fmt.Println(text) }
