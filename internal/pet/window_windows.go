//go:build windows

package pet

// Native Win32 layered-window engine, 100% pure Go syscalls via
// golang.org/x/sys/windows (zero CGO, zero external DLLs):
//
//   - a borderless per-pixel-alpha layered window
//     (WS_EX_LAYERED | WS_EX_TOPMOST | WS_EX_TOOLWINDOW | WS_EX_NOACTIVATE)
//   - a 96x96 32-bit ARGB top-down DIB section (gdi32) refreshed every
//     frame with UpdateLayeredWindow (user32)
//   - a 60 FPS game loop driven by a Win32 SetTimer: WM_TIMER fires inside
//     the GetMessage pump on the locked UI thread, so the pump can never
//     block the simulation and the simulation can never starve the pump
//   - GetCursorPos / SetCursorPos for the chase and the cursor-thief trick
//   - a right-click CreatePopupMenu context menu
//
// Threading contract — HWNDs have strict thread affinity: if the Go
// scheduler migrates the window-owning goroutine across OS threads,
// SetWindowPos and UpdateLayeredWindow silently fail to move the window.
//
//  1. Run() locks its OS thread before the first user32 call and holds it
//     for the lifetime of the message loop.
//  2. SetTimer(hwnd, 1, 16, 0) schedules the frame tick; WM_TIMER is
//     dispatched by the GetMessage loop, so GetCursorPos, the physics step,
//     the DIB render, UpdateLayeredWindow and SetWindowPos all run
//     synchronously inside wndProc on the window-owning thread.
//  3. No other goroutine ever touches the window.

import (
	"errors"
	"fmt"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// ── DLL procs ────────────────────────────────────────────────────────────

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")

	procRegisterClassExW              = user32.NewProc("RegisterClassExW")
	procCreateWindowExW               = user32.NewProc("CreateWindowExW")
	procDefWindowProcW                = user32.NewProc("DefWindowProcW")
	procGetMessageW                   = user32.NewProc("GetMessageW")
	procTranslateMessage              = user32.NewProc("TranslateMessage")
	procDispatchMessageW              = user32.NewProc("DispatchMessageW")
	procPostQuitMessage               = user32.NewProc("PostQuitMessage")
	procDestroyWindow                 = user32.NewProc("DestroyWindow")
	procShowWindow                    = user32.NewProc("ShowWindow")
	procSetTimer                      = user32.NewProc("SetTimer")
	procKillTimer                     = user32.NewProc("KillTimer")
	procSetWindowPos                  = user32.NewProc("SetWindowPos")
	procGetCursorPos                  = user32.NewProc("GetCursorPos")
	procSetCursorPos                  = user32.NewProc("SetCursorPos")
	procSetCapture                    = user32.NewProc("SetCapture")
	procReleaseCapture                = user32.NewProc("ReleaseCapture")
	procSystemParametersInfoW         = user32.NewProc("SystemParametersInfoW")
	procGetSystemMetrics              = user32.NewProc("GetSystemMetrics")
	procLoadCursorW                   = user32.NewProc("LoadCursorW")
	procGetDC                         = user32.NewProc("GetDC")
	procReleaseDC                     = user32.NewProc("ReleaseDC")
	procUpdateLayeredWindow           = user32.NewProc("UpdateLayeredWindow")
	procSetProcessDpiAwarenessContext = user32.NewProc("SetProcessDpiAwarenessContext")
	procSetProcessDPIAware            = user32.NewProc("SetProcessDPIAware")
	procCreatePopupMenu               = user32.NewProc("CreatePopupMenu")
	procAppendMenuW                   = user32.NewProc("AppendMenuW")
	procTrackPopupMenuEx              = user32.NewProc("TrackPopupMenuEx")
	procDestroyMenu                   = user32.NewProc("DestroyMenu")
	procSetForegroundWindow           = user32.NewProc("SetForegroundWindow")

	procCreateCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	procDeleteDC           = gdi32.NewProc("DeleteDC")
	procCreateDIBSection   = gdi32.NewProc("CreateDIBSection")
	procSelectObject       = gdi32.NewProc("SelectObject")
	procDeleteObject       = gdi32.NewProc("DeleteObject")

	procGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
)

// ── Win32 constants ──────────────────────────────────────────────────────

const (
	WS_POPUP         = 0x80000000
	WS_EX_LAYERED    = 0x00080000
	WS_EX_TOPMOST    = 0x00000008
	WS_EX_TOOLWINDOW = 0x00000080
	WS_EX_NOACTIVATE = 0x08000000

	SW_SHOWNOACTIVATE = 4

	WM_DESTROY     = 0x0002
	WM_PAINT       = 0x000F
	WM_TIMER       = 0x0113
	WM_QUIT        = 0x0012 // GetMessageW reports it by returning 0
	WM_MOUSEMOVE   = 0x0200
	WM_LBUTTONDOWN = 0x0201
	WM_LBUTTONUP   = 0x0202
	WM_RBUTTONDOWN = 0x0204
	WM_NULL        = 0x0000

	ULW_ALPHA      = 0x00000002
	AC_SRC_OVER    = 0
	AC_SRC_ALPHA   = 1
	DIB_RGB_COLORS = 0

	SW_HIDE = 0

	SPI_GETWORKAREA = 0x004F

	// SetWindowPos flags: reposition the layered window every frame with a
	// hard guarantee (UpdateLayeredWindow's pptDst is advisory on some
	// DWM/driver combinations and can leave the window pinned where
	// CreateWindowExW put it — the "stuck in the corner" bug).
	HWND_TOPMOST   = ^uintptr(0) // -1
	SWP_NOSIZE     = 0x0001
	SWP_NOACTIVATE = 0x0010

	IDC_ARROW = 32512

	TPM_RETURNCMD   = 0x0100
	TPM_RIGHTBUTTON = 0x0002
	TPM_NONOTIFY    = 0x0080

	MF_STRING    = 0x00000000
	MF_SEPARATOR = 0x00000800

	SM_CXSCREEN = 0
	SM_CYSCREEN = 1

	// timerIDFrame is the SetTimer id of the 60 FPS frame tick.
	timerIDFrame = 1

	// dpiAwarenessContextPerMonitorV2 is the opaque
	// DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 handle (as a uintptr
	// this is the two's-complement of -4).
	dpiAwarenessContextPerMonitorV2 = ^uintptr(3)

	menuSteal = 1
	menuAFK   = 2
	menuExit  = 3
)

// ── Win32 structs ────────────────────────────────────────────────────────

type point struct{ X, Y int32 }

type size struct{ CX, CY int32 }

type rect struct{ Left, Top, Right, Bottom int32 }

type msg struct {
	Hwnd    windows.HWND
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

type wndClassExW struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type bitmapInfoHeader struct {
	Size          uint32
	Width         int32
	Height        int32 // negative = top-down DIB
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPelsPerMeter int32
	YPelsPerMeter int32
	ClrUsed       uint32
	ClrImportant  uint32
}

type bitmapInfo struct {
	Header bitmapInfoHeader
	Colors [1]uint32
}

type blendFunc struct {
	BlendOp             byte
	BlendFlags          byte
	SourceConstantAlpha byte
	AlphaFormat         byte
}

// engine carries the per-frame render state between Run (which owns the
// GDI resources) and the WM_TIMER tick, which fires inside the message
// pump on the same locked OS thread.
type engine struct {
	pet    *Pet
	bounds Bounds

	hwnd      uintptr
	hdcScreen uintptr
	hdcMem    uintptr
	bits      unsafe.Pointer
	frame     []byte

	blend   blendFunc
	dstPos  point
	dstSize size
	srcPos  point

	last       time.Time
	boundsTick int
}

// ui is the live engine, published by Run before the message pump starts
// and read by wndProc's WM_TIMER case (same thread, so no synchronization).
var ui *engine

// Run launches the pet and blocks until the user picks Exit. It must be
// called on the main goroutine; the engine locks its own OS thread for the
// message pump.
func Run() error {
	// HWNDs have strict thread affinity: if the Go scheduler migrates this
	// goroutine to another OS thread, SetWindowPos and UpdateLayeredWindow
	// silently fail to move the window. Lock the thread for the whole
	// lifetime of the message loop — this must stay the very first line.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	// Opt into physical-pixel coordinates BEFORE any window, cursor or
	// screen-metrics call, so GetCursorPos and SetWindowPos speak the same
	// coordinate space on 125%/150% scaled Windows laptops.
	enableProcessDPIAwareness()

	bounds := queryBounds()
	p := New(bounds)
	activePet = p

	cb := syscall.NewCallback(wndProc)

	hInst, _, _ := procGetModuleHandleW.Call(0)
	className, err := windows.UTF16PtrFromString("GhostOperatorPet")
	if err != nil {
		return err
	}
	wc := wndClassExW{
		CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		LpfnWndProc:   cb,
		HInstance:     hInst,
		HCursor:       loadArrowCursor(),
		LpszClassName: className,
	}
	if ret, _, _ := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); ret == 0 {
		return fmt.Errorf("RegisterClassExW failed: %v", errWindows)
	}

	exStyle := uintptr(WS_EX_LAYERED | WS_EX_TOPMOST | WS_EX_TOOLWINDOW | WS_EX_NOACTIVATE)
	hwnd, _, _ := procCreateWindowExW.Call(
		exStyle,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(mustUTF16("GhostOperator"))),
		WS_POPUP, // borderless
		100, 100, SpriteSize, SpriteSize,
		0, 0, hInst, 0,
	)
	if hwnd == 0 {
		return fmt.Errorf("CreateWindowExW failed: %v", errWindows)
	}

	// ── 60 FPS frame tick: SetTimer right after CreateWindowExW ──
	// A ~16ms user timer (id 1, no callback proc) wakes the blocking
	// GetMessage pump below with WM_TIMER, and every frame — cursor
	// sample, physics step, render, UpdateLayeredWindow, SetWindowPos —
	// runs synchronously inside wndProc on this locked UI thread. That
	// guarantees deterministic movement on every Windows 10/11 machine:
	// the pump can never block without a timer, and no goroutine ever
	// calls SetWindowPos across threads.
	procSetTimer.Call(hwnd, timerIDFrame, 16, 0)
	defer procKillTimer.Call(hwnd, timerIDFrame)

	procShowWindow.Call(hwnd, SW_SHOWNOACTIVATE)

	// ── 96x96 32-bit ARGB top-down DIB section ──
	hdcScreen, _, _ := procGetDC.Call(0)
	defer procReleaseDC.Call(0, hdcScreen)
	hdcMem, _, _ := procCreateCompatibleDC.Call(hdcScreen)
	defer procDeleteDC.Call(hdcMem)

	bmi := bitmapInfo{
		Header: bitmapInfoHeader{
			Size:     uint32(unsafe.Sizeof(bitmapInfoHeader{})),
			Width:    SpriteSize,
			Height:   -SpriteSize, // top-down
			Planes:   1,
			BitCount: 32,
		},
	}
	var bitsPtr unsafe.Pointer
	hBmp, _, _ := procCreateDIBSection.Call(
		hdcMem,
		uintptr(unsafe.Pointer(&bmi)),
		DIB_RGB_COLORS,
		uintptr(unsafe.Pointer(&bitsPtr)),
		0, 0,
	)
	if hBmp == 0 || bitsPtr == nil {
		return fmt.Errorf("CreateDIBSection failed: %v", errWindows)
	}
	oldBmp, _, _ := procSelectObject.Call(hdcMem, hBmp)
	defer procDeleteObject.Call(oldBmp)

	ui = &engine{
		pet:       p,
		bounds:    bounds,
		hwnd:      hwnd,
		hdcScreen: hdcScreen,
		hdcMem:    hdcMem,
		bits:      bitsPtr,
		frame:     make([]byte, SpriteSize*SpriteSize*4),
		blend:     blendFunc{AC_SRC_OVER, 0, 255, AC_SRC_ALPHA},
		dstSize:   size{SpriteSize, SpriteSize},
		srcPos:    point{0, 0},
		last:      time.Now(),
	}

	// ── Message pump: blocks until WM_QUIT; the frame timer wakes it
	// every ~16ms, so blocking here never stalls the animation. ──
	var m msg
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if ret == 0 { // WM_QUIT posted by WM_DESTROY: clean exit
			return nil
		}
		if ret == ^uintptr(0) { // -1: GetMessageW itself failed
			return fmt.Errorf("GetMessageW failed: %v", errWindows)
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}

// enableProcessDPIAwareness declares the process DPI-aware so GetCursorPos
// and SetWindowPos agree on physical screen pixels: without it, a
// DPI-virtualized process gets GetCursorPos in physical pixels while its
// windows are scaled (or vice versa), and the ghost lands offset on
// 125%/150% scaled laptops. Per-monitor-v2 is preferred (Windows 10
// 1703+), with the Vista-era SetProcessDPIAware as fallback.
func enableProcessDPIAwareness() {
	if procSetProcessDpiAwarenessContext.Find() == nil {
		if ret, _, _ := procSetProcessDpiAwarenessContext.Call(dpiAwarenessContextPerMonitorV2); ret != 0 {
			return
		}
	}
	procSetProcessDPIAware.Call()
}

// frameTick is the 60 FPS body of the game loop. It runs synchronously
// inside WM_TIMER, on the locked UI thread that owns the window.
func (e *engine) frameTick() {
	now := time.Now()
	dt := now.Sub(e.last)
	e.last = now

	// Refresh screen metrics every ~2s (taskbar moves, DPI changes).
	e.boundsTick++
	if e.boundsTick%120 == 0 {
		e.bounds = queryBounds()
	}

	mx, my, ok := cursorPos()
	if !ok {
		mx, my = e.pet.lastMX, e.pet.lastMY
	}
	e.pet.Update(dt, MouseState{X: mx, Y: my}, e.bounds)

	// Execute the cursor-thief's SetCursorPos command, if any.
	if warp := e.pet.TakeCursorWarp(); warp.OK {
		procSetCursorPos.Call(
			uintptr(int32(warp.X)), uintptr(int32(warp.Y)),
		)
	}

	// Render + blit + move in a single UpdateLayeredWindow call.
	img := Render(e.pet)
	argbToBgra(img.Pix, e.frame)
	copyFrame(e.frame, e.bits)
	e.dstPos.X = int32(e.pet.X) - SpriteSize/2
	e.dstPos.Y = int32(e.pet.Y) - SpriteSize/2
	procUpdateLayeredWindow.Call(
		e.hwnd,
		e.hdcScreen,
		uintptr(unsafe.Pointer(&e.dstPos)), // pptDst: authoritative position
		uintptr(unsafe.Pointer(&e.dstSize)),
		e.hdcMem,
		uintptr(unsafe.Pointer(&e.srcPos)),
		0, // no color key: per-pixel alpha only
		uintptr(unsafe.Pointer(&e.blend)),
		ULW_ALPHA,
	)
	// Hard-guarantee the screen position on EVERY single frame with the
	// same (winX, winY) just passed as UpdateLayeredWindow's pptDst,
	// keeping the ghost topmost without stealing focus or resizing. This
	// is the authoritative move; ULW's pptDst alone is not reliable
	// everywhere.
	procSetWindowPos.Call(
		e.hwnd,
		HWND_TOPMOST,
		uintptr(e.dstPos.X), uintptr(e.dstPos.Y),
		0, 0,
		SWP_NOSIZE|SWP_NOACTIVATE,
	)
}

// copyFrame copies the prepared BGRA frame into the DIB bits. The DIB
// pointer travels as unsafe.Pointer end-to-end (never a uintptr detour) to
// stay within the unsafe.Pointer rules.
func copyFrame(frame []byte, bits unsafe.Pointer) {
	dst := unsafe.Slice((*byte)(bits), len(frame))
	copy(dst, frame)
}

// argbToBgra converts the renderer's premultiplied RGBA into the BGRA
// byte order a 32bpp Windows DIB expects.
func argbToBgra(src []uint8, dst []byte) {
	for i := 0; i < SpriteSize*SpriteSize; i++ {
		o := i * 4
		dst[o+0] = src[o+2] // B
		dst[o+1] = src[o+1] // G
		dst[o+2] = src[o+0] // R
		dst[o+3] = src[o+3] // A
	}
}

// cursorEverSeen latches the first real cursor sample. Some sessions
// (fresh boot, disconnected RDP, no input yet) answer GetCursorPos with a
// stale (0, 0); without this latch the ghost would dive into the top-left
// corner and sit there — the reported "stuck in the corner" bug.
var cursorEverSeen bool

// cursorPos wraps GetCursorPos (returns ok=false on headless sessions and
// before any real cursor sample, so the caller keeps its last known mouse).
func cursorPos() (float64, float64, bool) {
	var pt point
	ret, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	if ret == 0 {
		return 0, 0, false // call failed: never trust the zeroed POINT
	}
	if !cursorEverSeen {
		if pt.X == 0 && pt.Y == 0 {
			return 0, 0, false // (0,0) sentinel before the first real move
		}
		cursorEverSeen = true
	}
	return float64(pt.X), float64(pt.Y), true
}

// queryBounds reads screen size + the taskbar-aware work area.
func queryBounds() Bounds {
	w, _, _ := procGetSystemMetrics.Call(SM_CXSCREEN)
	h, _, _ := procGetSystemMetrics.Call(SM_CYSCREEN)
	var r rect
	procSystemParametersInfoW.Call(SPI_GETWORKAREA, 0, uintptr(unsafe.Pointer(&r)), 0)
	return Bounds{
		W: int(w), H: int(h),
		WorkLeft: int(r.Left), WorkRight: int(r.Right),
		WorkTop: int(r.Top), WorkBottom: int(r.Bottom),
	}
}

func loadArrowCursor() uintptr {
	cur, _, _ := procLoadCursorW.Call(0, uintptr(IDC_ARROW))
	return cur
}

func mustUTF16(s string) *uint16 {
	ptr, err := windows.UTF16PtrFromString(s)
	if err != nil {
		panic(err)
	}
	return ptr
}

// ── Window procedure ─────────────────────────────────────────────────────

var (
	activePet  *Pet
	errWindows = errors.New("win32 call failed")
)

func wndProc(hwnd, msg, wparam, lparam uintptr) uintptr {
	switch uint32(msg) {
	case WM_TIMER:
		// The 60 FPS frame tick (timer id 1): sample the cursor, step the
		// physics, render into the DIB and move the window — all here, on
		// the locked UI thread that owns the window.
		if ui != nil && wparam == timerIDFrame {
			ui.frameTick()
		}
		return 0
	case WM_LBUTTONDOWN:
		procSetCapture.Call(hwnd)
		if activePet != nil {
			if x, y, ok := cursorPos(); ok {
				activePet.PressDown(x, y)
			}
		}
		return 0
	case WM_MOUSEMOVE:
		if activePet != nil && wparam != 0 { // wparam = MK_* flags; nonzero while a button is held
			if x, y, ok := cursorPos(); ok {
				activePet.PressMove(x, y)
			}
		}
		return 0
	case WM_LBUTTONUP:
		procReleaseCapture.Call(hwnd)
		if activePet != nil {
			if x, y, ok := cursorPos(); ok {
				activePet.PressUp(x, y)
			}
		}
		return 0
	case WM_RBUTTONDOWN:
		showMenu(hwnd)
		return 0
	case WM_PAINT:
		// Layered windows refresh via UpdateLayeredWindow; nothing to paint.
		return 0
	case WM_DESTROY:
		procPostQuitMessage.Call(0)
		return 0
	}
	ret, _, _ := procDefWindowProcW.Call(hwnd, msg, wparam, lparam)
	return ret
}

// showMenu builds and tracks the right-click context menu. The menu text is
// rebuilt on every open so the AFK toggle always shows its current state.
func showMenu(hwnd uintptr) {
	procSetForegroundWindow.Call(hwnd) // classic trick so the menu dismisses cleanly

	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	appendMenuItem(menu, menuSteal, "Steal Cursor Now! 👻")
	appendMenuItem(menu, menuAFK, afkMenuLabel())
	appendMenuItem(menu, 0, "-") // separator (MF_SEPARATOR)
	appendMenuItem(menu, menuExit, "Exit GhostOperator")

	x, y, _ := cursorPos()
	cmd, _, _ := procTrackPopupMenuEx.Call(
		hwnd,
		TPM_RETURNCMD|TPM_RIGHTBUTTON|TPM_NONOTIFY,
		uintptr(int32(x)), uintptr(int32(y)),
		hwnd, 0,
	)
	procDestroyMenu.Call(menu)
	procPostMessageWStub(hwnd)

	switch int(cmd) {
	case menuSteal:
		if activePet != nil {
			activePet.StealNow()
		}
	case menuAFK:
		if activePet != nil {
			activePet.ToggleAFK()
		}
	case menuExit:
		procDestroyWindow.Call(hwnd)
	}
}

func appendMenuItem(menu uintptr, id uintptr, text string) {
	if id == 0 && text == "-" {
		procAppendMenuW.Call(menu, MF_SEPARATOR, 0, 0)
		return
	}
	procAppendMenuW.Call(menu, MF_STRING, id, uintptr(unsafe.Pointer(mustUTF16(text))))
}

// afkMenuLabel reflects the current auto-thief state.
func afkMenuLabel() string {
	if activePet != nil && activePet.AFKThief {
		return "Auto Cursor-Thief (AFK Mode): ON"
	}
	return "Auto Cursor-Thief (AFK Mode): OFF"
}

// procPostMessageWStub posts WM_NULL so TrackPopupMenu's internal loop
// unwinds cleanly on a WS_EX_NOACTIVATE window.
func procPostMessageWStub(hwnd uintptr) {
	user32.NewProc("PostMessageW").Call(hwnd, WM_NULL, 0, 0)
}
