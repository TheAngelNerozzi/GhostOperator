<div align="center">

# 👻 GhostOperator (GO) v1.6.0-alpha
**The High-Performance Visual Automation Agent for Desktop Ecosystems**  
[![License: MIT](https://img.shields.io/badge/License-MIT-purple.svg)](https://opensource.org/licenses/MIT)
[![Go Report Card](https://goreportcard.com/badge/github.com/TheAngelNerozzi/ghostoperator)](https://goreportcard.com/report/github.com/TheAngelNerozzi/ghostoperator)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](http://makeapullrequest.com)

[**Website**](https://ghostoperator.vercel.app/) • [**Documentation**](#-features) • [**Install**](#-installation--downloads)

</div>

---

GhostOperator is a highly optimized, fully open-source autonomous agent designed for seamless integration with local AI models (LLMs). It interacts with your computer physically (Mouse/Keyboard) identically to how a human does. By natively seeing your screen without APIs or network latency, GhostOperator automates workflows securely on your local machine using state-of-the-art vision models.

## 🚀 Features

- 🎮 **Arcade Mode (New in v1.6.0)**: A game-like, zero-friction landing experience — **Magic Mission Cards** (☕ Stay-Awake keep-alive ghost, 🔌 1-Click Claude/Cursor MCP auto-installer with safe config backup, 🎯 Point & Shoot playground, 🧠 AI Brain Check), a **Magic Action Recorder** (🔴 record your clicks → ▶️ replay at 🐢/🐇/⚡ speeds), a 30-second guided tour and an auto-opened browser (`--no-browser` to disable).
- 🧠 **Ollama Integration**: Reasoning-powered automation parsing using local models like Moondream.
- 🔌 **Native MCP Server (`ghost --mcp`)**: Exposes GhostOperator as a Model Context Protocol tool provider over stdio for **Claude Code**, **Cursor** and **Windsurf** — zero external daemons, pure JSON-RPC 2.0.
- 💤 **Simulation / Fallback Mode**: On a fresh machine without Ollama, the binary *never panics or silently closes*: it logs a friendly warning, boots the dashboard anyway and reports `"ollama_connected": false` on `/api/health` so the UI can show a clean setup banner.
- 📦 **Fully Self-Contained Binary**: The dashboard HTML/CSS/JS is compiled into the executable via `go:embed` and served with `http.FS` — move `ghost.exe` to `Downloads`, `Desktop` or a USB stick and it still works with zero external asset dependencies.
- ⚡ **PhantomPulse™ Engine**: Ultra-fast image compression and grid resolution adaptation that adjusts dynamically to your hardware.
- 🐢 **Native Hardware Fallback**: A built-in adaptive mechanism that accurately detects slow or weak core CPUs, increasing operation budgets and decoupling execution limits automatically to prevent crashes.
- 🎯 **Grid Vision System™**: Alphanumeric coordinate mapping for sub-pixel precision and native smart actions (`DOUBLE_CLICK`, `CLICK`, `TYPE`).
- 🌗 **Ghost Mode UI**: A gorgeous minimalist monochrome HTTP dashboard featuring light/dark mode toggles and real-time hardware telemetry feedback (127.0.0.1:7474).
- 🖱️ **Organic "Ghost Glide" Simulation**: Moves the mouse with human-like cubic deceleration, achieving realistic UI interactions that gracefully bypass robotic detectors.
- ⚡ **Zero-AI Mode (Pure Go CORDIC Engine)**: Deterministic actions with **no Ollama required** — `ghost act` / `ghost run --no-ai` on the CLI and a Quick Action Bar + Live Grid Preview directly in the dashboard (`POST /api/act`, `GET /api/grid-preview`), with speed profiles **Fast ~48ms / Normal ~96ms / Stealth ~200ms**.

## 🏗 Architecture Focus

Built explicitly without heavy CGO linkages to keep it 100% portable:
- `/cmd/ghost`: Core executable and CLI orchestration bindings (`--mcp` flag included).
- `/internal/vision`: Vision engine capable of compressing arrays seamlessly and Grid System rendering.
- `/internal/automation`: Precise mechanical input simulation via OS system calls (Ghost Glide™).
- `/internal/llm`: The localized Reasoning client routing to Ollama APIs, with strict loopback/SSRF validation.
- `/internal/mcp`: Native Model Context Protocol server (JSON-RPC 2.0 over stdio).
- `/pkg/ui`: Embedded HTML/CSS/JS Dashboard (`go:embed`) with local state persistence configurations (`config.json`).

---

## 💻 System Requirements

GhostOperator’s performance is directly bound to your hardware's capability to run Local LLMs (Ollama + Moondream). 

| Component | 🐢 Minimum (Fallback Mode Active) | ⚡ Recommended (Real-Time Fluid) |
| :--- | :--- | :--- |
| **OS** | Windows 10/11 (64-bit) | Windows 11 / AWS EC2 (`g4dn.xlarge`) |
| **CPU** | 2 Cores (e.g., Celeron, old i3) | 8+ Cores (e.g., Core i7, Ryzen 7) |
| **GPU** | Integrated Intel/AMD Graphics | **Dedicated Nvidia** (RTX 3060+, T4, A100) |
| **RAM** | 8 GB | 16 GB+ |
| **Pacing** | ~2 to 20 mins per action *(Be patient!)* | **~1.5 to 2.5 seconds** per action |

---

## 📥 Installation & Downloads

GhostOperator relies exclusively on [Ollama](https://ollama.com/) to process vision locally. For your privacy, not a single snapshot leaves your network. 

### <img src="https://upload.wikimedia.org/wikipedia/commons/e/e0/Git-logo.svg" height="20" align="absmiddle" /> Quick Setup Wizard
All platforms can perform a quick installation wizard:

```bash
git clone https://github.com/TheAngelNerozzi/ghostoperator
cd ghostoperator
```

### <img src="https://upload.wikimedia.org/wikipedia/commons/4/48/Markdown-mark.svg" height="20" align="absmiddle" /> Clean Build (all platforms)

The binary is 100% Go (`CGO_ENABLED=0`) and bundles all dashboard assets, so it runs from **any folder** with zero external file dependencies:

```powershell
# Windows
CGO_ENABLED=0 go build -ldflags "-s -w" -o ghost.exe ./cmd/ghost

# macOS / Linux
CGO_ENABLED=0 go build -ldflags "-s -w" -o ghost ./cmd/ghost
```

> **v1.6.0-alpha note:** you can copy `ghost.exe` to `Downloads`, `Desktop` or a USB drive — the HTTP dashboard (`127.0.0.1:7474`) is served from assets compiled into the binary via `go:embed`, never from disk paths.

### <img src="https://upload.wikimedia.org/wikipedia/commons/4/48/Markdown-mark.svg" height="20" align="absmiddle" /> Platform Binaries
*GhostOperator automatically asks to install **Moondream 1.8B** (~940MB, ultra-lightweight and efficient for modern CPUs/integrative GPUs) during initial setup!*

<details open>
<summary><b>🟦 Windows (Native)</b></summary>

Currently, the primary supported operating system with native `user32.dll` acceleration logic.

```powershell
# Run the automated PowerShell installer
.\setup.ps1

# Or build natively from source
go build -ldflags "-s -w" -o ghost.exe ./cmd/ghost
.\ghost.exe
```
</details>

<details>
<summary><b>🍎 macOS (Apple Silicon / Intel)</b></summary>

*Note: Automation bindings for MacOS are under active community development. Setup primarily boots the core web UI and engine tests.*

```bash
# Run the bash installer
chmod +x setup.sh
./setup.sh

# Or build from source
go build -o ghost ./cmd/ghost
./ghost
```
</details>

<details>
<summary><b>🐧 Linux (X11 / Wayland)</b></summary>

*Note: Requires `xdotool` or specific Wayland compositor permissions to cast ghost movements.*

```bash
# General Linux Installation
chmod +x setup.sh
./setup.sh

# Compiling binaries
go build -o ghost ./cmd/ghost
./ghost
```
</details>

---

## 📖 User Manual & Prompting Guide

Once the Ghost Dashboard is running on `127.0.0.1:7474`, you simply talk to it. The **Action Modifier Engine** reads your intent to interact accurately with the OS.

### 1. Opening Desktop Apps (Double-Clicks)
Currently, a single mouse click on a Windows desktop icon only *selects* it. If you want into launch applications or open files, use the **Abre** (open) verb to instantly trigger the `DOUBLE_CLICK` protocol:
- ✅ *"Open the recycle bin"*
- ✅ *"Open the Firefox browser"*
- ✅ *"Open the downloads folder"*

### 2. General Web & UI Interaction (Single Clicks)
For generic OS navigation, browser usage, or dismissing popups, simply phrase it naturally:
- ✅ *"Click the accept button"*
- ✅ *"Find the browser and click on it"*
- ✅ *"Close the window"*

---

## 🔌 MCP — Use GhostOperator inside Claude Code, Cursor & Windsurf

v1.6.0-alpha ships a native **Model Context Protocol (MCP)** server speaking JSON-RPC 2.0 over stdio. One line, no daemon, no config file wrangling:

```bash
claude mcp add ghostoperator ghost.exe --mcp
```

For **Cursor** / **Windsurf**, add the same command shape to `mcp.json`:

```json
{
  "mcpServers": {
    "ghostoperator": {
      "command": "ghost.exe",
      "args": ["--mcp"]
    }
  }
}
```

### Exposed MCP tools

| Tool | Description |
| :--- | :--- |
| `visual_inspect_and_act` | Captures the screen, applies the alphanumeric **Grid Vision** overlay (A1..Z50), queries the local VLM (`moondream` via Ollama) and executes organic **CORDIC Bézier** mouse/keyboard actions through the Ghost Glide engine. Supports `intent`, optional `grid_density` override and `dry_run`. |
| `get_visual_status` | Returns the hardware profile, screen resolution, active grid density, Ollama connectivity and the last mission telemetry. |

Protocol guarantees:
- When `--mcp` is passed, all banners/logs are routed to **stderr** and JSON-RPC responses own **stdout**, so the protocol stream is never corrupted.
- If Ollama is unreachable, `visual_inspect_and_act` degrades gracefully: it returns grid diagnostics in **Simulation / Fallback mode** and never synthesizes input.

---

## ⚡ Zero-AI Mode — Deterministic CORDIC Engine (No Ollama Required)

Everything in this section runs on **pure Grid Vision math + the CORDIC cubic Bézier executor**. The local VLM is never contacted: actions are deterministic, repeatable and work on machines with no LLM installed.

### CLI: one-shot actions

```bash
# Click a Grid Vision cell with the stealth profile (~200ms glide)
ghost act --cell J14 --action click --profile stealth

# Raw pixel target, fast profile (~48ms glide)
ghost act --xy "960,540" --action double_click --profile fast

# Type text (Unicode) without any AI
ghost act --cell B4 --action type --text "hello world"
```

### CLI: deterministic workflows

```yaml
# workflow.yaml — minimal Zero-AI workflow subset
- cell: J14
  action: click
  profile: stealth
- xy: "500, 300"
  action: type
  text: mission online
  profile: fast
```

```bash
ghost run workflow.yaml --no-ai
```

`--no-ai` is required so scripts never silently depend on Ollama. Speed profiles: `fast` (~48ms), `normal` (~96ms, default), `stealth` (~200ms). Every glide checks the emergency-stop flag between CORDIC waypoints.

### Dashboard: Quick Action Bar & Live Grid Preview

The embedded console at `127.0.0.1:7474` gained a flagship upgrade:

- **Mode Indicator Pill** in the header: `🟢 VLM + CORDIC Mode`, `⚡ Zero-AI Pure Math Mode` or `🟡 Simulation / Fallback Mode` (driven by `/api/health`), with a 1-click Ollama setup guide modal when offline.
- **Zero-AI Quick Action Bar**: pick a grid cell (`J14`) or `X,Y` pixels, an action (`Click` / `Double-Click` / `Type`), a speed profile and hit **Execute Ghost Glide** — backed by `POST /api/act`, protected by the same double-submit cookie CSRF middleware as every other POST endpoint.
- **Live Screen Grid Viewer**: `GET /api/grid-preview` renders the current screen with the alphanumeric `A1..Z50` overlay inside the dashboard; click any cell on the frame to fill the target automatically. On headless machines it returns a clean diagnostic frame instead of failing.
- **Enhanced Mission Terminal**: color-coded timestamps, `ms`/`µs` latency badges, Clear Logs and one-click **Copy MCP Config**.

---

## 💤 Simulation / Fallback Mode

On a fresh machine — no Ollama installed, `moondream` missing, or the service stopped — GhostOperator v1.6.0-alpha **never panics and never silently closes**:

1. A clear, friendly warning is printed to stdout (and streamed to the dashboard SSE logs).
2. The web dashboard still boots on `http://127.0.0.1:7474` in **Simulation / Fallback Mode**.
3. `/api/health` exposes `"ollama_connected": false` (plus `"mode": "simulation"`), so the UI renders a clean setup banner with the exact fix: install Ollama → `ollama pull moondream`.
4. Missions requested while offline run a hardware-only diagnostic (screen resolution + Grid Vision overlay, **no input actions are synthesized**).

Configuration is equally defensive: the user config directory is created with `os.MkdirAll(..., 0700)` and `config.json` is written with `0600` permissions.

---

## 🎮 Arcade Mode — Zero-Friction UX (New in v1.6.0-alpha)

Double-click `ghost.exe` (no arguments) and three things happen automatically: the dashboard boots on `127.0.0.1:7474`, your **default browser opens** to it (disable with `--no-browser` for headless/CI), and a friendly **"Ghost Ready!"** welcome splash greets first-time users with an optional 30-second guided tour. Everything below works with **zero terminal typing and zero JSON editing**, in English (default), Español, Français or 中文.

### Magic Mission Cards

- **☕ Stay Awake Mode (Keep-Alive Ghost):** one animated toggle; the cursor glides in an invisible organic CORDIC arc every 90 seconds so Slack/Teams/your PC never sleep, with a live session timer.
- **🔌 Connect to Claude / Cursor (1-Click Auto-Installer):** `POST /api/mcp/install` detects `claude_desktop_config.json` / `~/.cursor/mcp.json`, backs the file up as `.ghost-backup-<timestamp>` and injects the `ghostoperator` MCP entry — no manual JSON editing. Existing entries are always preserved.
- **🎯 Visual Click Playground (Point & Shoot):** click anywhere on the live screen preview to drop a glowing 🎯 reticle, then hit **Launch Ghost** and watch the cursor glide there.
- **🧠 AI Brain Check:** a friendly, non-scary status card — Zero-AI Mode already works at 100% speed without any AI, with a 1-click Ollama setup guide for natural-language missions.

### Magic Action Recorder (🔴 Record → ▶️ Play)

Press **Record My Moves**, perform your clicks, press **ESC** (or Stop) — the sequence is saved as a mission card in `<user config dir>/ghostoperator/missions/` with `0600` permissions. Every mission card has a big **▶️ Play** button and a speed selector: **🐢 Chill** (stealth glides, 1.5× pauses), **🐇 Normal** (mirrors the recording), **⚡ Turbo** (fast glides, pauses compressed to 40%). Recording polls the cursor via `user32.dll` (`GetCursorPos`/`GetAsyncKeyState`, pure syscalls) on Windows and degrades to a graceful no-op on headless machines.

### Arcade vs Pro

The header pill toggles between **🎮 Arcade / Easy Mode** (default, mission cards) and **⚡ Pro / Dev Console** (the full mission terminal, quick action bar and grid viewer). The choice persists in `localStorage`, and English is the strict default language on fresh installs.

---

## 🧪 Testing and CI

We value clean code and robust mechanics. GhostOperator is rigorously tested over 80% coverage on internal modules:

```bash
# Run the full test suite
go test ./... -v -count=1

# Run benchmarks
go test ./internal/core/... -bench=.
```

## 🤝 Roadmap (v2.0 Beta Planning)
- [ ] Integration with multi-step reasoning models via LangChain/Go.
- [ ] Full memory tracking for cross-app session retention.

## 🫱 Help Wanted — Native Input Bindings

The engine architecture is 100% cross-platform, but the low-level input bindings need platform experts:

- **🍎 macOS**: Native `CoreGraphics` (`CGEventPost`) bindings in `internal/automation/executor_darwin.go` and `internal/machine/darwin.go` to replace the current logging stubs.
- **🐧 Linux**: `XTest` (`Xlib`) / `libinput` bindings in `internal/automation/executor_linux.go` and `internal/machine/linux.go` for real X11/Wayland cursor control.

If you know either stack, open a PR — the MCP tools and the PhantomPulse pipeline are already wired end-to-end and will light up automatically once the bindings land.

<br>

<div align="center">
  Built by <b>Angel Nerozzi - Open Source</b> 🛸✨👻<br>
  <i>"No machine can replace the human spark, but it shouldn't have to push the buttons either."</i>
</div>
