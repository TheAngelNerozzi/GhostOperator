//go:build windows

package record

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// Virtual-key codes for the recorder poller.
const (
	vkLButton = 0x01
	vkEscape  = 0x1B
)

var (
	user32               = windows.NewLazySystemDLL("user32.dll")
	procGetCursorPos     = user32.NewProc("GetCursorPos")
	procGetAsyncKeyState = user32.NewProc("GetAsyncKeyState")
)

// winPoint mirrors the Win32 POINT structure.
type winPoint struct {
	x, y int32
}

// WindowsPoller reads cursor and button state via pure user32 syscalls
// (CGO_ENABLED=0 friendly).
type WindowsPoller struct{}

// NewPlatformPoller returns the native poller for the current OS.
func NewPlatformPoller() Poller { return WindowsPoller{} }

// Position returns the current cursor position in screen pixels.
func (WindowsPoller) Position() (int, int, bool) {
	var pt winPoint
	ret, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	if ret == 0 {
		return 0, 0, false
	}
	return int(pt.x), int(pt.y), true
}

// PrimaryDown reports whether the left mouse button is currently held.
func (WindowsPoller) PrimaryDown() bool {
	ret, _, _ := procGetAsyncKeyState.Call(vkLButton)
	return ret&0x8000 != 0
}

// EscapePressed reports whether the ESC key is currently held.
func (WindowsPoller) EscapePressed() bool {
	ret, _, _ := procGetAsyncKeyState.Call(vkEscape)
	return ret&0x8000 != 0
}
