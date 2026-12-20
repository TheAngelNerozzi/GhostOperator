//go:build !windows

package main

import "errors"

func run() error { return errors.New("GhostOperator is a Windows-only desktop pet (user32/gdi32)") }
