//go:build windows

package main

// The entire Win32 engine: one layered window, one 16ms timer, one lerp.
// run() locks its OS thread for life (HWNDs have thread affinity) and the
// whole simulation runs on that one thread inside the GetMessage pump,
// woken every ~16ms by WM_TIMER.

import (
	"bytes"
	_ "embed"
	"errors"
	"image/png"
	"math"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

//go:embed ghost.png
var ghostPNG []byte

// Win32 constants (MSDN canonical values; one-shot flags are inlined at call sites).
const (
	WS_EX_LAYERED              = 0x00080000
	WS_EX_TOPMOST              = 0x00000008
	WS_EX_TOOLWINDOW           = 0x00000080
	WS_EX_NOACTIVATE           = 0x08000000
	WM_TIMER                   = 0x0113
	HWND_TOPMOST               = ^uintptr(0) // -1
	SWP_NOSIZE, SWP_NOACTIVATE = 0x0001, 0x0010
	menuSteal, menuExit        = 1, 2
	timerIDFrame               = 1
	spriteW, spriteH           = 96, 96
)

// Procs hit every frame stay cached; one-shot calls use inline NewProc.
var (
	user32 = windows.NewLazySystemDLL("user32.dll")
	gdi32  = windows.NewLazySystemDLL("gdi32.dll")

	procDefWindowProcW      = user32.NewProc("DefWindowProcW")
	procGetMessageW         = user32.NewProc("GetMessageW")
	procDispatchMessageW    = user32.NewProc("DispatchMessageW")
	procGetCursorPos        = user32.NewProc("GetCursorPos")
	procSetCursorPos        = user32.NewProc("SetCursorPos")
	procGetSystemMetrics    = user32.NewProc("GetSystemMetrics")
	procSetWindowPos        = user32.NewProc("SetWindowPos")
	procUpdateLayeredWindow = user32.NewProc("UpdateLayeredWindow")
	procSetDPIContext       = user32.NewProc("SetProcessDpiAwarenessContext")
)

// Exact-ABI Win32 structs (fields mirror MSDN order).
type point struct{ X, Y int32 }

type wndClassExW struct {
	CbSize, Style                            uint32
	LpfnWndProc                              uintptr
	CbClsExtra, CbWndExtra                   int32
	HInstance, HIcon, HCursor, HbrBackground uintptr
	LpszMenuName, LpszClassName              *uint16
	HIconSm                                  uintptr
}

type bitmapInfoHeader struct {
	Size                         uint32
	Width, Height                int32 // negative Height = top-down DIB
	Planes, BitCount             uint16
	Compression, SizeImage       uint32
	XPelsPerMeter, YPelsPerMeter int32
	ClrUsed, ClrImportant        uint32
}

var (
	hwnd, hdcScreen, frameDC uintptr
	spriteBits               unsafe.Pointer // DIB memory, 96x96 BGRA
	sprite                   []byte         // composed premultiplied BGRA frame
	screenW, screenH         int
	bobStart                 time.Time
	onScreen                 bool    // false until the first valid GetCursorPos
	ghostX, ghostY           float64 // window top-left, screen pixels
	trackX, trackY           float64 // last cursor sample (hover target + flip)
	facing                   = 1     // +1 = as drawn; -1 = mirrored
	steal                    struct {
		active       bool
		start        time.Time
		ax, ay       float64 // anchor: where the cursor was found
		lastX, lastY float64 // last injected position (abort check)
	}
)

// run creates the window and pumps messages until Exit (main goroutine only).
func run() error {
	// HWNDs have strict thread affinity: lock this goroutine to one OS thread
	// for the whole life of the message loop, before any user32 call.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	enableDPI()
	sw, _, _ := procGetSystemMetrics.Call(0) // SM_CXSCREEN
	sh, _, _ := procGetSystemMetrics.Call(1) // SM_CYSCREEN
	screenW, screenH = int(sw), int(sh)
	if err := prepSprite(); err != nil {
		return err
	}
	// The very first valid GetCursorPos call: materialize directly on the
	// cursor so the ghost never starts stuck at the spawn point (100,100).
	if mx, my, ok := cursorPos(); ok {
		onScreen, ghostX, ghostY = true, mx-48, my-88
	}

	hInst, _, _ := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetModuleHandleW").Call(0)
	cls := utf16("GhostOperator")
	wc := wndClassExW{CbSize: uint32(unsafe.Sizeof(wndClassExW{})), LpfnWndProc: syscall.NewCallback(wndProc), HInstance: hInst, LpszClassName: cls}
	if ret, _, _ := user32.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&wc))); ret == 0 {
		return errors.New("RegisterClassExW failed")
	}
	hwnd, _, _ = user32.NewProc("CreateWindowExW").Call(
		uintptr(WS_EX_LAYERED|WS_EX_TOPMOST|WS_EX_TOOLWINDOW|WS_EX_NOACTIVATE),
		uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(utf16("GhostOperator"))),
		0x80000000 /*WS_POPUP: borderless*/, 100, 100, spriteW, spriteH, 0, 0, hInst, 0)
	if hwnd == 0 {
		return errors.New("CreateWindowExW failed")
	}

	// One 32bpp top-down DIB section: the sprite's whole life is a memcpy into it.
	hdcScreen, _, _ = user32.NewProc("GetDC").Call(0)
	defer user32.NewProc("ReleaseDC").Call(0, hdcScreen)
	frameDC, _, _ = gdi32.NewProc("CreateCompatibleDC").Call(hdcScreen)
	defer gdi32.NewProc("DeleteDC").Call(frameDC)
	bmi := bitmapInfoHeader{Size: uint32(unsafe.Sizeof(bitmapInfoHeader{})), Width: spriteW, Height: -spriteH, Planes: 1, BitCount: 32} // 32bpp BI_RGB needs no color table
	var bits unsafe.Pointer
	hBmp, _, _ := gdi32.NewProc("CreateDIBSection").Call(frameDC, uintptr(unsafe.Pointer(&bmi)), 0 /*DIB_RGB_COLORS*/, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if hBmp == 0 || bits == nil {
		return errors.New("CreateDIBSection failed")
	}
	gdi32.NewProc("SelectObject").Call(frameDC, hBmp)
	spriteBits = bits

	uploadSprite() // initial upload so the ghost is visible from tick one
	user32.NewProc("ShowWindow").Call(hwnd, 4 /*SW_SHOWNOACTIVATE*/)

	// The 60 FPS heartbeat: WM_TIMER every ~16ms wakes the blocking pump.
	bobStart = time.Now()
	user32.NewProc("SetTimer").Call(hwnd, timerIDFrame, 16, 0)

	var m [6]uintptr // raw MSG buffer (48B >= 44B MSG on win64)
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m[0])), 0, 0, 0)
		if ret == 0 { // WM_QUIT posted by WM_DESTROY: clean exit
			return nil
		}
		if ret == ^uintptr(0) {
			return errors.New("GetMessageW failed")
		}
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m[0])))
	}
}

// enableDPI opts into physical-pixel coordinates (GetCursorPos == SetWindowPos space).
func enableDPI() {
	if procSetDPIContext.Find() == nil {
		if ret, _, _ := procSetDPIContext.Call(^uintptr(3)); ret != 0 {
			return // per-monitor v2 (the opaque (HANDLE)-4 context)
		}
	}
	user32.NewProc("SetProcessDPIAware").Call() // Vista-era fallback
}

// prepSprite decodes the embedded 88x88 ghost.png (At().RGBA() already returns
// premultiplied alpha) and composes it centered into the 96x96 BGRA DIB frame.
func prepSprite() error {
	img, err := png.Decode(bytes.NewReader(ghostPNG))
	if err != nil {
		return err
	}
	sprite = make([]byte, spriteW*spriteH*4)
	b := img.Bounds()
	ox, oy := (spriteW-b.Dx())/2, (spriteH-b.Dy())/2
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := img.At(x, y).RGBA()
			i := ((y-b.Min.Y+oy)*spriteW + x - b.Min.X + ox) * 4
			sprite[i], sprite[i+1], sprite[i+2], sprite[i+3] = byte(bl>>8), byte(g>>8), byte(r>>8), byte(a>>8)
		}
	}
	return nil
}

// uploadSprite: memcpy the composed frame into the DIB, push via UpdateLayeredWindow.
func uploadSprite() {
	copy(unsafe.Slice((*byte)(spriteBits), len(sprite)), sprite)
	blend := &struct{ BlendOp, BlendFlags, SourceConstantAlpha, AlphaFormat byte }{0, 0, 255, 1} // AC_SRC_OVER, opaque, AC_SRC_ALPHA
	procUpdateLayeredWindow.Call(hwnd, hdcScreen,
		uintptr(unsafe.Pointer(&point{X: int32(ghostX), Y: int32(ghostY)})),
		uintptr(unsafe.Pointer(&struct{ CX, CY int32 }{spriteW, spriteH})),
		frameDC, uintptr(unsafe.Pointer(&point{})), 0, // pptSrc = DIB top-left
		uintptr(unsafe.Pointer(blend)), 2 /*ULW_ALPHA*/)
}

// flipSprite mirrors the frame in place and re-uploads it.
func flipSprite() {
	for y := range spriteH {
		row := sprite[y*spriteW*4 : (y+1)*spriteW*4]
		for i, j := 0, spriteW-1; i < j; i, j = i+1, j-1 {
			a, b := row[i*4:i*4+4], row[j*4:j*4+4]
			a[0], b[0] = b[0], a[0]
			a[1], b[1] = b[1], a[1]
			a[2], b[2] = b[2], a[2]
			a[3], b[3] = b[3], a[3]
		}
	}
	uploadSprite()
}

// cursorPos wraps GetCursorPos; ok=false means never trust the zeroed POINT.
func cursorPos() (x, y float64, ok bool) {
	var pt point
	r, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	return float64(pt.X), float64(pt.Y), r != 0
}

// frameTick is the whole simulation, inside WM_TIMER on the locked UI thread.
func frameTick() {
	t := time.Since(bobStart).Seconds()
	if mx, my, ok := cursorPos(); ok {
		if !onScreen {
			onScreen = true               // first valid sample: materialize on the cursor,
			ghostX, ghostY = mx-48, my-88 // never at the spawn point (100,100)
		}
		if steal.active && math.Abs(mx-steal.lastX)+math.Abs(my-steal.lastY) > 8 {
			steal.active = false // user moved their mouse: abort instantly
		}
		trackX, trackY = mx, my
	}
	if steal.active { // drive the stolen cursor along a sin/cos figure-eight
		u := time.Since(steal.start).Seconds() / 4 // 4-second theft
		if u >= 1 {                                // time's up: put the cursor back where it was found
			steal.active = false
			procSetCursorPos.Call(uintptr(int32(steal.ax)), uintptr(int32(steal.ay)))
		} else {
			theta := u * 2 * math.Pi
			sx := min(max(steal.ax+140*math.Sin(theta), 8), float64(screenW)-8)
			sy := min(max(steal.ay+90*math.Sin(theta)*math.Cos(theta), 8), float64(screenH)-8)
			procSetCursorPos.Call(uintptr(int32(sx)), uintptr(int32(sy)))
			steal.lastX, steal.lastY = sx, sy
			trackX, trackY = sx, sy // the ghost visibly pulls the cursor
		}
	}
	if !onScreen {
		return
	}
	// Glide toward the hover spot — centered on the tip, 88px above it so the
	// sprite never blocks clicks — with gentle vertical bobbing.
	targetX, targetY := trackX-48, trackY-88
	ghostX += (targetX - ghostX) * 0.22
	ghostY += (targetY - ghostY) * 0.22
	if targetX < ghostX-2 && facing != -1 { // face the travel direction
		facing = -1 // (2px deadzone stops idle flip-flicker)
		flipSprite()
	} else if targetX > ghostX+2 && facing != 1 {
		facing = 1
		flipSprite()
	}
	bobY := math.Sin(t*4.0) * 4.0
	procSetWindowPos.Call(hwnd, HWND_TOPMOST, // hard-guarantee pos + topmost every tick
		uintptr(int32(ghostX)), uintptr(int32(ghostY+bobY)), 0, 0, SWP_NOSIZE|SWP_NOACTIVATE)
}

// beginSteal anchors the figure-eight at the cursor; it runs on WM_TIMER ticks.
func beginSteal() {
	if steal.active {
		return
	}
	mx, my, ok := cursorPos()
	if !ok {
		return
	}
	steal.active, steal.start = true, time.Now()
	steal.ax = min(max(mx, 160), float64(screenW)-160)
	steal.ay = min(max(my, 120), float64(screenH)-130)
	steal.lastX, steal.lastY = mx, my
}

func wndProc(h, m, wp, lp uintptr) uintptr {
	switch uint32(m) {
	case WM_TIMER: // our only timer (id 1): the 60 FPS frame tick
		frameTick()
		return 0
	case 0x0205: // WM_RBUTTONUP
		showMenu(h)
		return 0
	case 0x000F: // WM_PAINT: layered windows refresh via UpdateLayeredWindow
		return 0
	case 0x0002: // WM_DESTROY
		user32.NewProc("PostQuitMessage").Call(0)
		return 0
	}
	ret, _, _ := procDefWindowProcW.Call(h, m, wp, lp)
	return ret
}

// showMenu is the whole UI: steal the cursor now, or exit.
func showMenu(h uintptr) {
	user32.NewProc("SetForegroundWindow").Call(h) // so the menu dismisses cleanly
	menu, _, _ := user32.NewProc("CreatePopupMenu").Call()
	if menu == 0 {
		return
	}
	user32.NewProc("AppendMenuW").Call(menu, 0 /*MF_STRING*/, menuSteal, uintptr(unsafe.Pointer(utf16("Steal Cursor Now! 👻"))))
	user32.NewProc("AppendMenuW").Call(menu, 0 /*MF_STRING*/, menuExit, uintptr(unsafe.Pointer(utf16("Exit GhostOperator"))))
	x, y, _ := cursorPos()
	cmd, _, _ := user32.NewProc("TrackPopupMenuEx").Call(h, 0x0100|0x0002|0x0080 /*RETURNCMD|RIGHTBUTTON|NONOTIFY*/, uintptr(int32(x)), uintptr(int32(y)), h, 0)
	user32.NewProc("DestroyMenu").Call(menu)
	user32.NewProc("PostMessageW").Call(h, 0 /*WM_NULL*/, 0, 0) // unwind the menu loop on a NOACTIVATE window
	switch cmd {
	case menuSteal:
		beginSteal()
	case menuExit:
		user32.NewProc("DestroyWindow").Call(h) // → WM_DESTROY → WM_QUIT → pump returns
	}
}

func utf16(s string) *uint16 { p, _ := windows.UTF16PtrFromString(s); return p }
