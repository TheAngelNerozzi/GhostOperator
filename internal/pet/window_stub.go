//go:build !windows

package pet

import "errors"

// ErrUnsupportedPlatform is returned on macOS/Linux. The pet's brain
// (state machine, physics, renderer) is fully cross-platform and covered
// by tests on every OS; only the Win32 layered-window shell is
// Windows-only by design (user32/gdi32 syscalls).
var ErrUnsupportedPlatform = errors.New(
	"GhostOperator v2.0 is a Windows desktop pet (user32/gdi32 layered window); " +
		"this platform builds the pet logic for tests and CI only")

// Run is the non-Windows stub: it reports the platform limitation instead
// of starting a window.
func Run() error { return ErrUnsupportedPlatform }
