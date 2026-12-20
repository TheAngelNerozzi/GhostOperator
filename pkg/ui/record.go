package ui

// Magic Action Recorder endpoints: start/stop a recording session, list and
// replay saved missions. All POST endpoints are protected by the shared
// double-submit cookie CSRF middleware.

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/TheAngelNerozzi/ghostoperator/internal/machine"
	"github.com/TheAngelNerozzi/ghostoperator/internal/record"
	"github.com/TheAngelNerozzi/ghostoperator/pkg/config"
)

// recorderState is the dashboard-wide recording session.
type recorderState struct {
	mu       sync.Mutex
	recorder *record.Recorder
	name     string     // user-provided name for the mission being recorded
	playMu   sync.Mutex // serializes mission playback
	cfg      *config.AppConfig
	m        machine.Machine
}

// registerRecordEndpoints wires /api/record/* into the dashboard mux.
func registerRecordEndpoints(mux *http.ServeMux, cfg *config.AppConfig, cfgMu *sync.RWMutex, m machine.Machine) {
	state := &recorderState{cfg: cfg, m: m}

	// POST /api/record/start — begin capturing clicks (ESC or Stop ends it).
	mux.HandleFunc("/api/record/start", csrfMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", 405)
			return
		}
		var req struct {
			Name string `json:"name"`
		}
		_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&req) // body optional

		state.mu.Lock()
		defer state.mu.Unlock()
		if state.recorder == nil {
			state.recorder = record.NewRecorder(record.NewPlatformPoller())
		}
		if err := state.recorder.Start(); err != nil {
			writeJSON(w, map[string]interface{}{"status": "error", "message": err.Error()})
			return
		}
		state.name = record.SanitizeName(req.Name)
		writeJSON(w, map[string]interface{}{"status": "recording", "message": "Perform your clicks. Press ESC or click Stop Recording when done."})
	}))

	// POST /api/record/stop — finish, persist (0600) and return the mission.
	mux.HandleFunc("/api/record/stop", csrfMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", 405)
			return
		}
		state.mu.Lock()
		if state.recorder == nil {
			state.mu.Unlock()
			http.Error(w, "No recording session", 400)
			return
		}
		mission, err := state.recorder.Stop()
		pendingName := state.name
		state.name = ""
		state.mu.Unlock()
		if err != nil {
			writeJSON(w, map[string]interface{}{"status": "error", "message": err.Error()})
			return
		}
		if mission == nil {
			writeJSON(w, map[string]interface{}{"status": "error", "message": "nothing was captured"})
			return
		}
		if pendingName != "" {
			mission.Name = record.SanitizeName(pendingName)
		} else if mission.Name == "" {
			mission.Name = record.SanitizeName("")
		}

		cfgMu.RLock()
		dir := config.MissionsDir()
		cfgMu.RUnlock()

		if len(mission.Steps) == 0 {
			writeJSON(w, map[string]interface{}{
				"status":  "empty",
				"mission": mission.Name,
				"message": "No clicks captured. On headless machines (CI/servers) there is no cursor to record; on a real desktop perform at least one click.",
			})
			return
		}
		if err := record.SaveMission(dir, mission); err != nil {
			writeJSON(w, map[string]interface{}{"status": "error", "message": err.Error()})
			return
		}
		writeJSON(w, map[string]interface{}{
			"status":      "saved",
			"mission":     mission.Name,
			"steps":       len(mission.Steps),
			"duration_ms": mission.DurationMs,
		})
	}))

	// GET /api/record/status — live recording indicator for the UI.
	mux.HandleFunc("/api/record/status", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method Not Allowed", 405)
			return
		}
		state.mu.Lock()
		defer state.mu.Unlock()
		if state.recorder == nil {
			writeJSON(w, map[string]interface{}{"recording": false, "elapsed_ms": 0, "steps": 0})
			return
		}
		running, elapsed, steps := state.recorder.Status()
		writeJSON(w, map[string]interface{}{"recording": running, "elapsed_ms": elapsed, "steps": steps})
	})

	// GET /api/record/list — saved mission cards.
	mux.HandleFunc("/api/record/list", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method Not Allowed", 405)
			return
		}
		cfgMu.RLock()
		dir := config.MissionsDir()
		cfgMu.RUnlock()
		writeJSON(w, map[string]interface{}{"missions": record.ListMissions(dir)})
	})

	// POST /api/record/play — replay a saved mission (chill/normal/turbo).
	mux.HandleFunc("/api/record/play", csrfMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", 405)
			return
		}
		var req struct {
			Name  string `json:"name"`
			Speed string `json:"speed"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&req); err != nil || req.Name == "" {
			http.Error(w, "Invalid JSON body: name is required", 400)
			return
		}
		if !state.playMu.TryLock() {
			writeJSON(w, map[string]interface{}{"status": "busy", "message": "another mission is playing"})
			return
		}
		defer state.playMu.Unlock()

		cfgMu.RLock()
		dir := config.MissionsDir()
		actCfg := state.cfg
		cfgMu.RUnlock()

		mission, err := record.LoadMission(dir, req.Name)
		if err != nil {
			writeJSON(w, map[string]interface{}{"status": "error", "message": err.Error()})
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		summary, err := record.ReplayMission(ctx, actCfg, state.m, mission, record.Speed(req.Speed), nil)
		if err != nil {
			if summary != nil {
				writeJSON(w, map[string]interface{}{"status": "partial", "summary": summary, "message": err.Error()})
			} else {
				writeJSON(w, map[string]interface{}{"status": "error", "message": err.Error()})
			}
			return
		}
		writeJSON(w, map[string]interface{}{"status": "success", "summary": summary})
	}))

	// POST /api/record/delete — remove a saved mission card.
	mux.HandleFunc("/api/record/delete", csrfMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", 405)
			return
		}
		var req struct {
			Name string `json:"name"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&req); err != nil || req.Name == "" {
			http.Error(w, "Invalid JSON body: name is required", 400)
			return
		}
		cfgMu.RLock()
		dir := config.MissionsDir()
		cfgMu.RUnlock()
		if err := record.DeleteMission(dir, req.Name); err != nil {
			writeJSON(w, map[string]interface{}{"status": "error", "message": err.Error()})
			return
		}
		writeJSON(w, map[string]interface{}{"status": "deleted", "mission": record.SanitizeName(req.Name)})
	}))
}
