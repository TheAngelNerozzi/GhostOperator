<div align="center">

# 👻 GhostOperator — The Minimalist Desktop Pet

**An 88×88 winking ghost that glides above your cursor at 60 FPS. The whole engine is <350 lines of Go.**

[![Release](https://img.shields.io/github/v/release/TheAngelNerozzi/GhostOperator?color=38bdf8&label=%E2%AC%87%EF%B8%8F%20download)](https://github.com/TheAngelNerozzi/GhostOperator/releases/latest)
[![License: MIT](https://img.shields.io/badge/License-MIT-purple.svg)](https://opensource.org/licenses/MIT)
[![Go Report Card](https://goreportcard.com/badge/github.com/TheAngelNerozzi/ghostoperator)](https://goreportcard.com/report/github.com/TheAngelNerozzi/ghostoperator)

**No AI bloat. No setup. One dependency. Just pure Go fun.**

⬇️ **[Download GhostOperator.exe](https://github.com/TheAngelNerozzi/GhostOperator/releases/latest/download/GhostOperator.exe)** ⬇️

*Double-click it. The ghost just appears. That's the whole install guide.*

</div>

---

## 🎮 What does the ghost do?

- 🏃 **Follows your cursor** — a smooth `0.22` lerp toward a hover spot centered on the arrow tip and 88 px above it, so the ghost never blocks a single click.
- 🌊 **Hovers & bobs** — a gentle `sin(t·4)·4` float keeps it alive even when your mouse is still.
- ⌨️ **Effortless menu** — the ghost deliberately floats 88 px above your cursor, so you never chase it: press **Ctrl+Alt+G** anywhere (global hotkey) or click the **system tray ghost** next to the clock (left- or right-click) and the same menu opens right at your pointer.
- ↔️ **Flips** to face its travel direction — the embedded sprite is mirrored and re-uploaded on the fly.
- 👻 **Cursor tricks** — right-click → `Cursor Tricks 🪄 ▸`: the classic **Figure-8 Loop** (free), or the supporter-only **Draw Heart ♥** along a `16sin³(t)` parametric heart. Touch your mouse and any trick lets go instantly; when time's up the cursor returns where it was found.
- 🎨 **Skins** — right-click → `Skins 👻 ▸`: Classic Ghost (free), plus **Matrix Hacker** (neon green + pixel shades), **Cyberpunk Neon** (magenta/cyan duotone), **24K Gold** and **Shadow Ninja** (obsidian + crimson headband) — all procedural tints, no extra assets.
- 💝 **Supporter Pack ($7)** — machine-locked keys **signed with Ed25519**, zero servers: click `Unlock Supporter Pack ($7) 🔑` (right-click the ghost, **Ctrl+Alt+G**, or the tray icon) and the app copies your Machine ID (`PC-XXXX` — SHA-256 over the Windows `MachineGuid`) to the clipboard, explains the flow and opens [ghostoperator.vercel.app/#supporter](https://ghostoperator.vercel.app/#supporter) pre-filled (`?pc=XXXX`). After your Solana payment, the serverless verifier (`/api/verify-tx`) checks the txid against mainnet and signs your personal `GHOST-<MC>-<SIGNATURE>` key with the issuer's Ed25519 private key — only the **public half** ships in this repo, so nobody can forge keys from the public source. The app verifies the signature fully offline via `crypto/ed25519` and locks the pack to your PC (`state.json` records the machine code and re-verifies on every start, so a key or state file shared on X.com is worthless everywhere else). Terminal shortcut: `.\GhostOperator.exe --unlock GHOST-<PC>-<SIGNATURE>` activates in one second from PowerShell or Win+R (confirmed in a dialog — the windowsgui exe has no console).
- 🚪 **Exit** — right-click → Exit. That's the whole UI.

## ✨ Why you'll like it

- 🪶 **One tiny `.exe`** — a fully independent program: no installer, no console window, nothing phones home.
- 🧩 **One dependency** — `golang.org/x/sys/windows` for the user32/gdi32 syscalls, `CGO_ENABLED=0`.
- 🛡️ **Never steals focus** — `WS_EX_LAYERED | WS_EX_TOPMOST | WS_EX_TOOLWINDOW | WS_EX_NOACTIVATE`, repositioned every tick with `SWP_NOSIZE | SWP_NOACTIVATE`.
- 🖥️ **DPI-correct** — `SetProcessDpiAwarenessContext(PER_MONITOR_AWARE_V2)` (with a `SetProcessDPIAware` fallback) keeps cursor and window in the same physical-pixel space on 125 %/150 % scaled laptops.
- 📖 **Readable in one sitting** — the entire Win32 engine is one 330-line file.

## 🖥️ Platform support

| Platform | Status |
| --- | --- |
| **Windows 10/11 (amd64)** | ✅ Full pet. |
| macOS / Linux | 🛠️ Builds for CI only (`pet_stub.go` reports the platform limit). |

## 🔨 Build & Test

```bash
go test ./...                       # any OS (CI builds the stub)
GOOS=windows GOARCH=amd64 go vet ./...

# The release binary (no console window, stripped):
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 \
  go build -ldflags "-s -w -H=windowsgui" -o dist/GhostOperator.exe ./cmd/ghost
```

## 📐 How it's built

```
cmd/ghost/
  main.go           entry point
  pet_windows.go    the whole engine: layered window + 60 FPS SetTimer loop + lerp
  pet_stub.go       non-Windows stub
  ghost.png         the embedded 88×88 sprite (premultiplied ARGB via UpdateLayeredWindow)
  resource.syso     Windows icon / manifest branding
```

One `runtime.LockOSThread()`-bound `GetMessage` pump, one 16 ms `SetTimer`, one lerp:
`GetCursorPos` → `ghost += (target − ghost) · 0.22` → `SetWindowPos(HWND_TOPMOST, …)`.
The premultiplied-ARGB sprite is uploaded with `UpdateLayeredWindow` once at startup and on every direction flip; on the first valid cursor sample the ghost materializes directly on your cursor — never at the spawn point.

## ❓ FAQ

**Is this malware?** No — it's <350 lines of pure Go that draw a cute ghost and occasionally move your pointer for 4 seconds after you *right-click and ask it to*. No network access, no persistence, no installer; delete the exe and it's gone.

**Why "GhostOperator"?** It started as a visual automation agent (v1.x), became a playful pet (v2.0), and is now the funniest possible use of `SetCursorPos` in under 350 lines of Go.

## 🤝 Sponsors

If the ghost made you smile, consider sponsoring the project — **USDT (Polygon)** via [WaLinz.com](https://walinz.com).

## 📄 License

MIT — see [LICENSE](LICENSE).
