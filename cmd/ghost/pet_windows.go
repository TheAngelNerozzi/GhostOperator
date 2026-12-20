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
	"image"
	"image/png"
	"math"
	"os"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

//go:embed ghost.png
var ghostPNG []byte

// Win32 constants (MSDN canonical values; one-shot flags are inlined at call sites).
const (
	WS_EX_LAYERED                  = 0x00080000
	WS_EX_TOPMOST                  = 0x00000008
	WS_EX_TOOLWINDOW               = 0x00000080
	WS_EX_NOACTIVATE               = 0x08000000
	WM_TIMER, WM_HOTKEY            = 0x0113, 0x0312
	MOD_ALT, MOD_CONTROL           = 0x0001, 0x0002
	WM_LBUTTONUP, WM_RBUTTONUP     = 0x0202, 0x0205 // ghost + tray mouse msgs
	HWND_TOPMOST                   = ^uintptr(0)    // -1
	SWP_NOSIZE, SWP_NOACTIVATE     = 0x0001, 0x0010
	trickFig8, trickHeart          = 1, 2 // cursor trick ids
	menuUnlock, menuExit           = 3, 4
	menuSkinBase                   = 100 // skins[i] uses menu id menuSkinBase+i
	MF_GRAYED, MF_CHECKED          = 0x1, 0x8
	MF_POPUP, MF_SEPARATOR         = 0x10, 0x800
	trayUID, trayCallback          = 1, 0x8001 // WM_APP+1: tray clicks land in wndProc
	hotkeyID                       = 1
	NIM_ADD, NIM_DEL               = 0, 2
	NIF_MESSAGE, NIF_ICON, NIF_TIP = 0x1, 0x2, 0x4
	timerIDFrame                   = 1
	spriteW, spriteH               = 96, 96
)

// Procs hit every frame stay cached; one-shot calls use inline NewProc.
var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")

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

// notifyIconDataW mirrors NOTIFYICONDATAW exactly (984B on x64): only the head
// fields are ever set — the tail keeps CbSize honest, and Shell_NotifyIconW
// matches tray entries by HWnd+UID.
type notifyIconDataW struct {
	CbSize                        uint32
	HWnd                          uintptr
	UID, UFlags, UCallbackMessage uint32
	HIcon                         uintptr
	SzTip                         [128]uint16
	UState, UStateMask            uint32
	SzInfo                        [256]uint16
	UVersion                      uint32
	SzInfoTitle                   [64]uint16
	DWInfoFlags                   uint32
	GuidItem                      [16]byte
	HBalloonIcon                  uintptr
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
		kind         int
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
	loadLicense()                            // restore Supporter Pack state + selected skin before prepSprite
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

	// The ghost floats 88px above the cursor and glides away from it, so
	// clicking the pet itself is a chase. Two effortless menu anchors:
	// a system-wide hotkey (best effort — another app may own Ctrl+Alt+G)
	// and the tray icon next to the clock; both open showMenu at the cursor.
	user32.NewProc("RegisterHotKey").Call(hwnd, hotkeyID, MOD_CONTROL|MOD_ALT, 0x47 /*VK_G*/)
	addTrayIcon()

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

// prepSprite decodes the embedded 88x88 ghost.png, applies the selected skin
// tint and composes it centered into the 96x96 premultiplied-BGRA DIB frame.
func prepSprite() error {
	img, err := png.Decode(bytes.NewReader(ghostPNG))
	if err != nil {
		return err
	}
	b := img.Bounds()
	src := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := img.At(x, y).RGBA()
			i := src.PixOffset(x-b.Min.X, y-b.Min.Y)
			src.Pix[i+3] = byte(a >> 8)
			if a > 0 { // un-premultiply to straight RGBA so tinting stays true
				src.Pix[i+0] = byte(r * 0xFF / a)
				src.Pix[i+1] = byte(g * 0xFF / a)
				src.Pix[i+2] = byte(bl * 0xFF / a)
			}
		}
	}
	tintSkin(src)
	sprite = make([]byte, spriteW*spriteH*4)
	ox, oy := (spriteW-b.Dx())/2, (spriteH-b.Dy())/2
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			i := src.PixOffset(x, y)
			r, g, bl, a := src.Pix[i], src.Pix[i+1], src.Pix[i+2], src.Pix[i+3]
			j := ((y+oy)*spriteW + x + ox) * 4
			sprite[j+0], sprite[j+1] = byte(uint16(bl)*uint16(a)/0xFF), byte(uint16(g)*uint16(a)/0xFF)
			sprite[j+2], sprite[j+3] = byte(uint16(r)*uint16(a)/0xFF), a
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
	if steal.active { // drive the stolen cursor along the selected trick
		u := time.Since(steal.start).Seconds() / 4 // 4-second trick
		if u >= 1 {                                // time's up: put the cursor back where it was found
			steal.active = false
			procSetCursorPos.Call(uintptr(int32(steal.ax)), uintptr(int32(steal.ay)))
		} else {
			theta := u * 2 * math.Pi
			dx, dy := 140*math.Sin(theta), 90*math.Sin(theta)*math.Cos(theta) // figure-8 loop
			if steal.kind == trickHeart {                                     // 16sin³(t), 13cos(t)-5cos(2t)-2cos(3t)-cos(4t)
				s := math.Sin(theta)
				hx, hy := 16*s*s*s, 13*math.Cos(theta)-5*math.Cos(2*theta)-2*math.Cos(3*theta)-math.Cos(4*theta)
				dx, dy = 9*hx, -9*(hy+2) // scaled, y-flipped for screen space, centered
			}
			sx := min(max(steal.ax+dx, 8), float64(screenW)-8)
			sy := min(max(steal.ay+dy, 8), float64(screenH)-8)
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

// beginSteal anchors the selected trick at the cursor; it runs on WM_TIMER ticks.
func beginSteal(kind int) {
	if steal.active {
		return
	}
	mx, my, ok := cursorPos()
	if !ok {
		return
	}
	steal.active, steal.kind, steal.start = true, kind, time.Now()
	steal.ax = min(max(mx, 160), float64(screenW)-160)
	steal.ay = min(max(my, 120), float64(screenH)-130)
	steal.lastX, steal.lastY = mx, my
}

func wndProc(h, m, wp, lp uintptr) uintptr {
	switch uint32(m) {
	case WM_TIMER: // our only timer (id 1): the 60 FPS frame tick
		frameTick()
		return 0
	case WM_RBUTTONUP: // right-click on the ghost itself
		showMenu(h)
		return 0
	case WM_HOTKEY: // Ctrl+Alt+G: menu right at the cursor, no chasing
		if uint32(wp) == hotkeyID {
			showMenu(h)
		}
		return 0
	case trayCallback: // tray icon click: wParam = uid, lParam = mouse msg
		switch uint32(lp) {
		case WM_LBUTTONUP, WM_RBUTTONUP:
			showMenu(h)
		}
		return 0
	case 0x000F: // WM_PAINT: layered windows refresh via UpdateLayeredWindow
		return 0
	case 0x0002: // WM_DESTROY: strip tray + hotkey, then quit
		removeTrayIcon()
		user32.NewProc("UnregisterHotKey").Call(h, hotkeyID)
		user32.NewProc("PostQuitMessage").Call(0)
		return 0
	}
	ret, _, _ := procDefWindowProcW.Call(h, m, wp, lp)
	return ret
}

// showMenu is the whole UI: skins, cursor tricks, Supporter Pack, exit.
func showMenu(h uintptr) {
	// A WS_EX_NOACTIVATE window never owns the foreground, and TrackPopupMenu
	// cancels instantly unless the menu's thread is foreground-ready (Win10/11).
	// Canonical tray-menu dance (MSDN KB135788): attach our input queue to the
	// current foreground thread, take the foreground ourselves, track the menu,
	// detach again, and post WM_NULL to unwind the menu loop.
	var foreThread uintptr
	if fore, _, _ := user32.NewProc("GetForegroundWindow").Call(); fore != 0 {
		foreThread, _, _ = user32.NewProc("GetWindowThreadProcessId").Call(fore, 0)
	}
	cur, _, _ := kernel32.NewProc("GetCurrentThreadId").Call()
	attached := foreThread != 0 && foreThread != cur
	if attached {
		user32.NewProc("AttachThreadInput").Call(cur, foreThread, 1)
	}
	user32.NewProc("SetForegroundWindow").Call(h) // so the menu opens and dismisses cleanly
	menu, _, _ := user32.NewProc("CreatePopupMenu").Call()
	if menu == 0 {
		return
	}
	defer user32.NewProc("DestroyMenu").Call(menu)

	skinsMenu, _, _ := user32.NewProc("CreatePopupMenu").Call()
	for i, s := range skins {
		label := s.label
		if s.supporter && !packUnlocked() {
			label += " 🔒"
		}
		flags := 0 /*MF_STRING*/
		if s.id == license.Skin {
			flags = MF_CHECKED
		}
		user32.NewProc("AppendMenuW").Call(skinsMenu, uintptr(flags), uintptr(menuSkinBase+i), uintptr(unsafe.Pointer(utf16(label))))
	}
	user32.NewProc("AppendMenuW").Call(menu, MF_POPUP, skinsMenu, uintptr(unsafe.Pointer(utf16("Skins 👻 ▸"))))

	tricksMenu, _, _ := user32.NewProc("CreatePopupMenu").Call()
	user32.NewProc("AppendMenuW").Call(tricksMenu, 0 /*MF_STRING*/, trickFig8, uintptr(unsafe.Pointer(utf16("Figure-8 Loop (Free)"))))
	heart := "Draw Heart ♥"
	if !packUnlocked() {
		heart += " 🔒"
	}
	user32.NewProc("AppendMenuW").Call(tricksMenu, 0 /*MF_STRING*/, trickHeart, uintptr(unsafe.Pointer(utf16(heart))))
	user32.NewProc("AppendMenuW").Call(menu, MF_POPUP, tricksMenu, uintptr(unsafe.Pointer(utf16("Cursor Tricks 🪄 ▸"))))

	if packUnlocked() {
		user32.NewProc("AppendMenuW").Call(menu, MF_GRAYED, 0, uintptr(unsafe.Pointer(utf16("Supporter Pack Active ✓"))))
	} else {
		user32.NewProc("AppendMenuW").Call(menu, 0 /*MF_STRING*/, menuUnlock, uintptr(unsafe.Pointer(utf16("Unlock Supporter Pack ($7) 🔑"))))
	}
	user32.NewProc("AppendMenuW").Call(menu, MF_SEPARATOR, 0, 0)
	user32.NewProc("AppendMenuW").Call(menu, 0 /*MF_STRING*/, menuExit, uintptr(unsafe.Pointer(utf16("Exit GhostOperator"))))

	x, y, _ := cursorPos()
	// Classic TrackPopupMenu — far more reliable than the Ex variant across
	// Windows 10/11 NOACTIVATE windows. LEFTALIGN|BOTTOMALIGN|RIGHTBUTTON pins
	// the menu to the cursor (bottom-aligned: it opens above the pointer, so
	// the screen/taskbar edge never clips it); RETURNCMD keeps the selection
	// handling inline below instead of a WM_COMMAND round-trip.
	cmd, _, _ := user32.NewProc("TrackPopupMenu").Call(menu,
		0x0000|0x0020|0x0002|0x0100, /*LEFTALIGN|BOTTOMALIGN|RIGHTBUTTON|RETURNCMD*/
		uintptr(int32(x)), uintptr(int32(y)), 0, h, 0)
	user32.NewProc("PostMessageW").Call(h, 0 /*WM_NULL*/, 0, 0) // MSDN-mandated unwind after tray/hotkey menus
	if attached {
		user32.NewProc("AttachThreadInput").Call(cur, foreThread, 0)
	}
	switch {
	case cmd >= menuSkinBase && cmd < menuSkinBase+uintptr(len(skins)):
		selectSkin(skins[cmd-menuSkinBase])
	case cmd == trickFig8:
		beginSteal(trickFig8)
	case cmd == trickHeart:
		if packUnlocked() {
			beginSteal(trickHeart)
		} else {
			lockedPrompt("Draw Heart ♥")
		}
	case cmd == menuUnlock:
		tryClipboardUnlock()
	case cmd == menuExit:
		user32.NewProc("DestroyWindow").Call(h) // → WM_DESTROY → WM_QUIT → pump returns
	}
}

// addTrayIcon pins a small ghost next to the clock — the always-there menu
// anchor. The embedded PNG becomes an HICON via CreateIconFromResourceEx
// (Vista+ GDI accepts PNG icon blobs); clicks come back as trayCallback.
func addTrayIcon() {
	sz, _, _ := procGetSystemMetrics.Call(49) // SM_CXSMICON (square icon)
	icon, _, _ := user32.NewProc("CreateIconFromResourceEx").Call(
		uintptr(unsafe.Pointer(&ghostPNG[0])), uintptr(len(ghostPNG)), 1, /*fIcon*/
		0x00030000, sz, sz, 0 /*LR_DEFAULTCOLOR*/)
	if icon == 0 { // old GDI or bad PNG: a stock icon keeps the tray alive
		icon, _, _ = user32.NewProc("LoadIconW").Call(0, 32512 /*IDI_APPLICATION*/)
	}
	tip, _ := windows.UTF16FromString("GhostOperator — Press Ctrl+Alt+G or Right-Click")
	nid := notifyIconDataW{CbSize: uint32(unsafe.Sizeof(notifyIconDataW{})), HWnd: hwnd,
		UID: trayUID, UFlags: NIF_MESSAGE | NIF_ICON | NIF_TIP,
		UCallbackMessage: trayCallback, HIcon: icon}
	copy(nid.SzTip[:], tip)
	shell32.NewProc("Shell_NotifyIconW").Call(NIM_ADD, uintptr(unsafe.Pointer(&nid)))
}

// removeTrayIcon deletes the tray entry on exit (HWnd+UID match is enough).
func removeTrayIcon() {
	nid := notifyIconDataW{CbSize: uint32(unsafe.Sizeof(notifyIconDataW{})), HWnd: hwnd, UID: trayUID}
	shell32.NewProc("Shell_NotifyIconW").Call(NIM_DEL, uintptr(unsafe.Pointer(&nid)))
}

// selectSkin switches the sprite skin (locked skins prompt for the pack).
func selectSkin(s skinDef) {
	if s.supporter && !packUnlocked() {
		lockedPrompt(s.label)
		return
	}
	if license.Skin == s.id {
		return
	}
	license.Skin = s.id
	_ = saveLicense() // best effort; the skin still applies in memory
	if err := prepSprite(); err == nil {
		uploadSprite()
	}
}

// lockedPrompt explains how to unlock a supporter-only item.
func lockedPrompt(what string) {
	msgBox("🔒 Supporter Pack required",
		what+" is part of the Supporter Pack ($7).\n\nCopy your key at ghostoperator.vercel.app/#supporter, then click 'Unlock Supporter Pack ($7) 🔑' in the ghost's menu.")
}

// tryClipboardUnlock validates a machine-locked GHOST-<MC>-<SIG> key pasted
// to the clipboard. Without one it copies this PC's Machine ID (PC-8F3A),
// explains the flow and opens the website with the code pre-filled (?pc=8F3A),
// so the buyer is two clicks from a personal key after paying.
func tryClipboardUnlock() {
	if key := readClipboard(); validateKey(key) {
		_ = unlockPack()
		msgBox("GhostOperator", "Supporter Pack Unlocked! All Skins & Heart Trick enabled.")
		return
	}
	mc := getMachineCode()
	writeClipboard("PC-" + mc)
	msgBox("GhostOperator",
		"Your Machine ID (PC-"+mc+") has been copied! Paste it on the website after your Solana payment to get your personal unlock key.")
	openSupporterSite(mc)
}

// msgBox shows a topmost info dialog (our window never takes focus).
func msgBox(title, text string) {
	user32.NewProc("MessageBoxW").Call(0,
		uintptr(unsafe.Pointer(utf16(text))), uintptr(unsafe.Pointer(utf16(title))),
		0x40|0x10000|0x40000 /*MB_ICONINFORMATION|MB_SETFOREGROUND|MB_TOPMOST*/)
}

// cliNotify reports --unlock results: the windowsgui exe has no attached
// console, so CLI feedback is a message box (topmost, like every dialog here).
func cliNotify(ok bool, text string) {
	if ok {
		msgBox("GhostOperator", text)
		return
	}
	msgBox("🔒 GhostOperator — Unlock Failed", text)
}

// openSupporterSite launches the #supporter section with this PC's machine
// code pre-filled (?pc=8F3A after the hash), so the key generator locks to it.
func openSupporterSite(mc string) {
	shell32.NewProc("ShellExecuteW").Call(0,
		uintptr(unsafe.Pointer(utf16("open"))),
		uintptr(unsafe.Pointer(utf16("https://ghostoperator.vercel.app/#supporter?pc="+mc))),
		0, 0, 1 /*SW_SHOWNORMAL*/)
}

// machineGUID returns the stable per-machine fingerprint: the Windows
// install's MachineGuid (HKLM\SOFTWARE\Microsoft\Cryptography), falling back
// to the hostname when the registry read fails. getMachineCode hashes it.
func machineGUID() string {
	if k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Cryptography`, registry.QUERY_VALUE); err == nil {
		defer k.Close()
		if v, _, err := k.GetStringValue("MachineGuid"); err == nil && v != "" {
			return v
		}
	}
	h, _ := os.Hostname()
	return h
}

// readClipboard returns CF_UNICODETEXT clipboard contents ("" on failure).
func readClipboard() string {
	opened := false
	for i := 0; i < 10 && !opened; i++ { // the clipboard may be briefly locked
		if r, _, _ := user32.NewProc("OpenClipboard").Call(hwnd); r != 0 {
			opened = true
		} else {
			time.Sleep(20 * time.Millisecond)
		}
	}
	if !opened {
		return ""
	}
	defer user32.NewProc("CloseClipboard").Call()
	h, _, _ := user32.NewProc("GetClipboardData").Call(13 /*CF_UNICODETEXT*/)
	if h == 0 {
		return ""
	}
	lock, _, _ := syscall.Syscall(kernel32.NewProc("GlobalLock").Addr(), 1, h, 0, 0)
	if lock == 0 {
		return ""
	}
	defer syscall.Syscall(kernel32.NewProc("GlobalUnlock").Addr(), 1, h, 0, 0)
	n, _, _ := syscall.Syscall(kernel32.NewProc("GlobalSize").Addr(), 1, h, 0, 0)
	if n == 0 || n > 4096 {
		n = 4096
	}
	// Copy the UTF-16 blob into Go memory via RtlMoveMemory: uintptr call args
	// keep every Pointer conversion vet-clean (no rule-6 roundtrips).
	buf := make([]uint16, n/2)
	syscall.Syscall6(kernel32.NewProc("RtlMoveMemory").Addr(), 3,
		uintptr(unsafe.Pointer(&buf[0])), lock, n/2*2, 0, 0, 0)
	for i, c := range buf {
		if c == 0 {
			return windows.UTF16ToString(buf[:i])
		}
	}
	return windows.UTF16ToString(buf)
}

// writeClipboard puts CF_UNICODETEXT on the clipboard (the Machine ID handoff).
func writeClipboard(s string) {
	opened := false
	for i := 0; i < 10 && !opened; i++ { // the clipboard may be briefly locked
		if r, _, _ := user32.NewProc("OpenClipboard").Call(hwnd); r != 0 {
			opened = true
		} else {
			time.Sleep(20 * time.Millisecond)
		}
	}
	if !opened {
		return
	}
	defer user32.NewProc("CloseClipboard").Call()
	u16, err := windows.UTF16FromString(s)
	if err != nil {
		return
	}
	h, _, _ := kernel32.NewProc("GlobalAlloc").Call(2 /*GMEM_MOVEABLE*/, uintptr(len(u16)*2))
	if h == 0 {
		return
	}
	lock, _, _ := syscall.Syscall(kernel32.NewProc("GlobalLock").Addr(), 1, h, 0, 0)
	if lock == 0 {
		kernel32.NewProc("GlobalFree").Call(h)
		return
	}
	// RtlMoveMemory copy keeps the UTF-16 blob vet-clean (no rule-6 roundtrips).
	syscall.Syscall6(kernel32.NewProc("RtlMoveMemory").Addr(), 3,
		lock, uintptr(unsafe.Pointer(&u16[0])), uintptr(len(u16)*2), 0, 0, 0)
	syscall.Syscall(kernel32.NewProc("GlobalUnlock").Addr(), 1, h, 0, 0)
	user32.NewProc("EmptyClipboard").Call()
	// SetClipboardData takes ownership of h on success; it stays ours on failure.
	if r, _, _ := user32.NewProc("SetClipboardData").Call(13 /*CF_UNICODETEXT*/, h); r == 0 {
		kernel32.NewProc("GlobalFree").Call(h)
	}
}

func utf16(s string) *uint16 { p, _ := windows.UTF16PtrFromString(s); return p }
