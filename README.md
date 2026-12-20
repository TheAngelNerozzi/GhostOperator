<div align="center">

# 👻 GhostOperator v2.0 — The Pure Go Desktop Pet

**A 2MB pure Go desktop pet that floats over your code, naps on your taskbar, and steals your cursor when you go AFK.**

[![Release](https://img.shields.io/github/v/release/TheAngelNerozzi/GhostOperator?color=38bdf8&label=%E2%AC%87%EF%B8%8F%20download)](https://github.com/TheAngelNerozzi/GhostOperator/releases/latest)
[![License: MIT](https://img.shields.io/badge/License-MIT-purple.svg)](https://opensource.org/licenses/MIT)
[![Go Report Card](https://goreportcard.com/badge/github.com/TheAngelNerozzi/ghostoperator)](https://goreportcard.com/report/github.com/TheAngelNerozzi/ghostoperator)
[![Tests](https://img.shields.io/badge/tests-100%25%20passing-16a34a)](#-build--test)

**No AI bloat. No setup. No dependencies. Just pure Go fun.**

⬇️ **[Download GhostOperator.exe (1.9 MB)](https://github.com/TheAngelNerozzi/GhostOperator/releases/latest/download/GhostOperator.exe)** ⬇️

*Double-click it. The ghost just appears. That's the whole install guide.*

</div>

---

## 🎮 What does the ghost do?

The pet runs a playful 60 FPS state machine with four moods:

| State | What happens |
| --- | --- |
| 🏃 **FOLLOW** | Smoothly chases your mouse with damped-spring Bézier physics, tilting into turns. Flick your mouse fast and it goes wide-eyed `O_O` and speeds up. |
| 😴 **NAP** | After **5 seconds** of stillness it drifts down, sits on your taskbar and naps with floating `Zzz` bubbles. |
| 👻 **CURSOR_THIEF** | After **30 seconds** AFK it wakes up mischievous, *grabs your cursor* and drags it along organic Bézier figure-eight loops for 5 seconds — then politely puts it back. **Touch your mouse at any moment and it lets go instantly.** Keeps your PC awake with style. |
| 🎉 **INTERACT** | **Click it** → 360° spin with floating hearts `♥`. **Grab & throw it** → real gravity, it bounces off the taskbar. **Right-click** → the menu: *Steal Cursor Now!* (on-demand hijack for videos), *Auto Cursor-Thief ON/OFF*, *Exit*. |

Everything is drawn procedurally — the silhouette, the eyes, the cyan `#38bdf8` glow, the `Zzz` and `♥` particles are all signed-distance-field math recomputed every frame into a per-pixel-alpha layered window (`UpdateLayeredWindow`). No images, no fonts, no DLLs.

## ✨ Why you'll like it

- 🪶 **1.9 MB single `.exe`** — smaller than your average emoji pack, and it's a fully independent program.
- 🙈 **Zero console window** — compiled with `-H=windowsgui`, double-click and only the ghost appears.
- 🧩 **Zero dependencies** — `user32.dll` / `gdi32.dll` syscalls through `golang.org/x/sys/windows`, `CGO_ENABLED=0`. Nothing is downloaded, nothing phones home, nothing is installed.
- 🛡️ **Click-through where it's transparent** — per-pixel hit testing: clicks pass through empty space around the ghost, and it never steals focus from your editor (`WS_EX_NOACTIVATE`).
- 🧠 **Anti-AFK with style** — the cursor theft doubles as a presence indicator for Slack/Teams while looking like a pet being a pet.
- 🧪 **Tested everywhere** — the entire brain (state machine, physics, renderer) is platform-agnostic and unit-tested on Windows, macOS and Linux CI.

## 🖥️ Platform support

| Platform | Status |
| --- | --- |
| **Windows 10/11 (amd64)** | ✅ Full pet — layered window, cursor physics, the whole show. |
| macOS / Linux | 🧠 The pet's brain compiles and passes all tests (cross-platform core); only the Win32 window shell is Windows-only. |

## 🔨 Build & Test

```bash
go test ./...            # the whole brain, any OS
go vet ./...

# The release binary (no console window, stripped):
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 \
  go build -ldflags "-s -w -H=windowsgui" -o dist/GhostOperator.exe ./cmd/ghost
```

## 📐 How it's built

```
cmd/ghost/          entry point (links the Windows icon resource)
internal/pet/       the pet
  pet.go            state machine: FOLLOW / NAP / CURSOR_THIEF / SPIN / DRAG / FALL
  physics.go        springs, easing, Bézier figure-eight theft path
  particles.go      Zzz / ♥ / spark glyphs (analytic SDF shapes)
  render.go         procedural ghost renderer (96x96 premultiplied ARGB)
  window_windows.go Win32 layered-window engine (pure syscalls, 60 FPS loop)
  window_stub.go    graceful non-Windows stub
internal/eml/       pure-Go CORDIC math framework (sin/cos/sqrt, cubic Bézier)
```

The ghost chases with a tunable damped spring, the theft path rides two cubic Bézier loops through the CORDIC framework in `internal/eml`, and every frame is blended with premultiplied-alpha "source over" compositing straight into a top-down DIB section. Emergency stop: touching your physical mouse during a theft releases the cursor instantly — the pet checks the delta between the real cursor and its own last injected position every frame.

## ❓ FAQ

**Is this malware?** No — it's ~2,900 lines of pure Go that move a cute ghost and occasionally your mouse pointer for 5 seconds. No network access, no persistence, no installer; delete the exe and it's gone. Source is 100% readable right here.

**Can it interfere with my work?** It never steals focus, it's click-through where transparent, and you can disable the AFK thief from the right-click menu.

**Why "GhostOperator"?** It started as a visual automation agent (v1.x) and pivoted into the funnest possible use of `SetCursorPos`.

## 🤝 Sponsors

If the ghost made you smile, consider sponsoring the project — **USDT (Polygon)** via [WaLinz.com](https://walinz.com).

## 📄 License

MIT — see [LICENSE](LICENSE).
