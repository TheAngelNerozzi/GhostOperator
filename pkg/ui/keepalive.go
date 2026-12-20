package ui

// Keep-Alive Ghost: a gentle presence engine that glides the cursor in a
// tiny organic CORDIC Bézier micro-arc every 90 seconds, so Slack / Teams /
// the OS never fall asleep while the user is away. Fully deterministic:
// no Ollama involved.

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"

	fast "github.com/TheAngelNerozzi/ghostoperator/internal/executor/fast"
	"github.com/TheAngelNerozzi/ghostoperator/internal/machine"
	"github.com/TheAngelNerozzi/ghostoperator/pkg/config"
)

// keepAliveInterval is the cadence of the presence micro-arc. It is a var so
// tests can shrink it instead of waiting 90 seconds.
var keepAliveInterval = 90 * time.Second

// keepAliveState is the single shared Keep-Alive session.
type keepAliveState struct {
	mu         sync.Mutex
	enabled    bool
	stopCh     chan struct{}
	startedAt  time.Time
	ticks      int
	curX, curY int
	sign       int // alternates the arc direction so the cursor stays in place
}

// registerKeepAliveEndpoints wires the Keep-Alive toggle/status endpoints.
func registerKeepAliveEndpoints(mux *http.ServeMux, cfg *config.AppConfig, cfgMu *sync.RWMutex, m machine.Machine) {
	ka := &keepAliveState{}
	if img, err := m.Capture(); err == nil {
		b := img.Bounds()
		ka.curX, ka.curY = b.Dx()/2, b.Dy()/2
	}

	// runLoop emits one organic micro-arc every interval until stopped.
	runLoop := func(state *keepAliveState) {
		ticker := time.NewTicker(keepAliveInterval)
		defer ticker.Stop()
		for {
			select {
			case <-state.stopCh:
				return
			case <-ticker.C:
				state.mu.Lock()
				x, y := state.curX, state.curY
				state.mu.Unlock()

				// A ~6px CORDIC Bézier micro-arc: enough to reset every
				// idle timer, invisible to the user.
				state.sign = -state.sign
				dx, dy := 6*state.sign, 4*state.sign
				mover := fast.NewFastMover(fast.ProfileNormal)
				path := mover.GeneratePath(x, y, x+dx, y+dy)
				for i := 1; i < len(path); i++ {
					if m.IsInterrupted() {
						break // emergency stop wins over presence
					}
					if err := m.Move(int(path[i][0]), int(path[i][1])); err != nil {
						break
					}
					if i < len(path)-1 {
						time.Sleep(2 * time.Millisecond)
					}
				}

				state.mu.Lock()
				state.ticks++
				state.curX, state.curY = x+dx, y+dy
				state.mu.Unlock()
			}
		}
	}

	// POST /api/keepalive — enable/disable the presence ghost.
	mux.HandleFunc("/api/keepalive", csrfMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", 405)
			return
		}
		var req struct {
			Enabled bool `json:"enabled"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON body", 400)
			return
		}

		ka.mu.Lock()
		if req.Enabled && !ka.enabled {
			ka.enabled = true
			ka.startedAt = time.Now()
			ka.ticks = 0
			ka.stopCh = make(chan struct{})
			go runLoop(ka)
		} else if !req.Enabled && ka.enabled {
			ka.enabled = false
			close(ka.stopCh)
		}
		writeJSON(w, keepAliveStatus(ka))
		ka.mu.Unlock()
	}))

	// GET /api/keepalive — live session status (toggle + session timer).
	mux.HandleFunc("/api/keepalive/status", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method Not Allowed", 405)
			return
		}
		ka.mu.Lock()
		defer ka.mu.Unlock()
		writeJSON(w, keepAliveStatus(ka))
	})
}

// keepAliveStatus snapshots the session (caller must hold ka.mu).
func keepAliveStatus(ka *keepAliveState) map[string]interface{} {
	status := map[string]interface{}{
		"enabled": ka.enabled,
		"ticks":   ka.ticks,
	}
	if ka.enabled {
		status["elapsed_s"] = int64(time.Since(ka.startedAt).Seconds())
		status["interval_s"] = int64(keepAliveInterval.Seconds())
	}
	return status
}
