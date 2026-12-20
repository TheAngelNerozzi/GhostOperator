package ui

// Zero-AI deterministic endpoints for the embedded dashboard:
//
//   POST /api/act          -> one deterministic CORDIC Bezier action (CSRF protected)
//   GET  /api/grid-preview -> live screen capture with the alphanumeric grid overlay

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"net/http"
	"sync"
	"time"

	"github.com/TheAngelNerozzi/ghostoperator/internal/core"
	"github.com/TheAngelNerozzi/ghostoperator/internal/machine"
	"github.com/TheAngelNerozzi/ghostoperator/internal/vision"
	"github.com/TheAngelNerozzi/ghostoperator/pkg/config"
)

// actState holds the per-dashboard deterministic act engine state.
type actState struct {
	mu   sync.Mutex // serializes Zero-AI actions: one glide at a time
	cfg  *config.AppConfig
	m    machine.Machine
	curX int // last known cursor X (start of the next glide)
	curY int
}

// registerActEndpoints wires the Zero-AI endpoints into the dashboard mux.
// curX/curY start at the screen center (deterministic first glide origin).
func registerActEndpoints(mux *http.ServeMux, cfg *config.AppConfig, cfgMu *sync.RWMutex, m machine.Machine) {
	state := &actState{cfg: cfg, m: m}
	if img, err := m.Capture(); err == nil {
		b := img.Bounds()
		state.curX, state.curY = b.Dx()/2, b.Dy()/2
	}

	// POST /api/act — deterministic Zero-AI action. Protected by the existing
	// double-submit cookie CSRF middleware like every other POST endpoint.
	mux.HandleFunc("/api/act", csrfMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", 405)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 4<<10) // 4KB is plenty for one action
		var req struct {
			Cell    string `json:"cell"`
			X       int    `json:"x"`
			Y       int    `json:"y"`
			Action  string `json:"action"`
			Text    string `json:"text"`
			Profile string `json:"profile"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON body", 400)
			return
		}

		if !state.mu.TryLock() {
			writeJSON(w, map[string]interface{}{"status": "busy", "message": "another Zero-AI action is gliding"})
			return
		}
		defer state.mu.Unlock()

		cfgMu.RLock()
		actCfg := state.cfg
		cfgMu.RUnlock()

		actReq := core.ActRequest{
			Cell:    req.Cell,
			X:       req.X,
			Y:       req.Y,
			Action:  req.Action,
			Text:    req.Text,
			Profile: req.Profile,
		}
		if actReq.Cell == "" && req.X == 0 && req.Y == 0 {
			http.Error(w, "No target: provide cell (e.g. J14) or x/y pixels", 400)
			return
		}

		res, err := core.RunDeterministicAct(actCfg, state.m, actReq, state.curX, state.curY)
		if err != nil {
			// Engine rejections (unknown action/profile, invalid or
			// out-of-grid cell, negative coords, capture failure) are all
			// request problems: 400 with the reason.
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if res.Status == "success" {
			state.curX, state.curY = res.X, res.Y
		}
		writeJSON(w, res)
	}))

	// GET /api/grid-preview — current screen with the alphanumeric Grid Vision
	// overlay as a base64 JPEG. In headless environments (no display, CI) it
	// falls back to a clean synthetic diagnostic frame instead of failing.
	mux.HandleFunc("/api/grid-preview", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method Not Allowed", 405)
			return
		}
		cfgMu.RLock()
		rows, cols := core.ParseGridDensity(cfg.GridDensity)
		cfgMu.RUnlock()

		mode := "live"
		var (
			frame image.Image
			err   error
		)
		if frame, err = m.Capture(); err != nil {
			// Headless / blocked capture: clean diagnostic frame, never a 500.
			mode = "diagnostic"
			frame = core.DiagnosticFrame(1280, 720)
		}

		gridData, err := vision.DrawGrid(frame, vision.GridConfig{Rows: rows, Cols: cols})
		if err != nil {
			writeJSON(w, map[string]interface{}{"mode": mode, "error": fmt.Sprintf("grid draw failed: %v", err)})
			return
		}

		b := frame.Bounds()
		writeJSON(w, map[string]interface{}{
			"mode":        mode,
			"image":       "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(gridData),
			"rows":        rows,
			"cols":        cols,
			"width":       b.Dx(),
			"height":      b.Dy(),
			"grid":        fmt.Sprintf("%dx%d", rows, cols),
			"captured_at": time.Now().Format(time.RFC3339),
		})
	})
}
