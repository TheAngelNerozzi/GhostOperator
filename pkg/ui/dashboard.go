// Package ui implements the local web dashboard ("Ghost Mode").
//
// All dashboard assets (HTML, CSS, JS) are compiled into the binary via
// go:embed, so the executable runs from any folder with zero external file
// dependencies.
package ui

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/TheAngelNerozzi/ghostoperator/internal/core"
	"github.com/TheAngelNerozzi/ghostoperator/internal/llm"
	"github.com/TheAngelNerozzi/ghostoperator/internal/machine"
	"github.com/TheAngelNerozzi/ghostoperator/internal/updater"
	"github.com/TheAngelNerozzi/ghostoperator/pkg/config"
)

//go:embed assets
var assetsFS embed.FS

// indexTemplate is the embedded dashboard page. {{VERSION}} and
// {{CSRF_TOKEN}} tokens are replaced at request time.
var indexTemplate = sync.OnceValue(func() string {
	b, err := fs.ReadFile(assetsFS, "assets/index.html")
	if err != nil {
		// Cannot happen: the file is compiled in by go:embed.
		panic("ui: embedded index.html missing: " + err.Error())
	}
	return string(b)
})

// renderIndex injects runtime values (version, CSRF token) into the
// embedded dashboard page.
func renderIndex(version string) string {
	return strings.NewReplacer(
		"{{VERSION}}", version,
		"{{CSRF_TOKEN}}", csrfToken,
	).Replace(indexTemplate())
}

// csrfToken is a random token generated once per server start for CSRF protection.
var csrfToken string

func init() {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		// crypto/rand should never fail on modern OSes
		fmt.Fprintf(os.Stderr, "FATAL: cannot generate CSRF token: %v\n", err)
		os.Exit(1)
	}
	csrfToken = hex.EncodeToString(b)
}

// validateCSRF checks the double-submit cookie pattern for POST requests.
func validateCSRF(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodPost {
		return true // Only validate POST requests
	}
	// Check cookie
	cookie, err := r.Cookie("ghost_csrf")
	if err != nil {
		http.Error(w, "Missing CSRF token", http.StatusForbidden)
		return false
	}
	// Check header or form value
	headerToken := r.Header.Get("X-CSRF-Token")
	formToken := r.FormValue("csrf_token")
	submittedToken := headerToken
	if submittedToken == "" {
		submittedToken = formToken
	}
	if submittedToken == "" || submittedToken != cookie.Value || submittedToken != csrfToken {
		http.Error(w, "Invalid CSRF token", http.StatusForbidden)
		return false
	}
	return true
}

// csrfMiddleware wraps an http.HandlerFunc with CSRF validation for POST requests.
func csrfMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && !validateCSRF(w, r) {
			return
		}
		next(w, r)
	}
}

// writeJSON encodes v as JSON and sets the Content-Type header.
func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		fmt.Printf("Warning: JSON encode error: %v\n", err)
	}
}

// NewHandler builds the complete dashboard HTTP handler (routes + embedded
// assets). It is exported so it can be exercised by tests without binding a
// port or opening a browser.
func NewHandler(version string, cfg *config.AppConfig, m machine.Machine, onStart func(string, func(string)) error) http.Handler {
	mux := http.NewServeMux()

	// Mutex to protect concurrent access to cfg
	var cfgMu sync.RWMutex

	var lastMetrics core.PulseMetrics

	// Serve the main dashboard page
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		// Set CSRF cookie on page load
		http.SetCookie(w, &http.Cookie{
			Name:     "ghost_csrf",
			Value:    csrfToken,
			Path:     "/",
			HttpOnly: false, // Needs to be readable by JS for double-submit
			SameSite: http.SameSiteStrictMode,
		})
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, renderIndex(version))
	})

	// Serve the embedded dashboard assets (CSS/JS) from the compiled binary.
	assetsSub, err := fs.Sub(assetsFS, "assets")
	if err != nil {
		// Cannot happen: the directory is compiled in by go:embed.
		panic("ui: embedded assets directory missing: " + err.Error())
	}
	mux.Handle("/assets/", http.StripPrefix("/assets/", http.FileServerFS(assetsSub)))

	// missionActive tracks whether a mission is currently running to prevent concurrent execution.
	var missionActive int32

	// Mission execution endpoint (streams Server-Sent Events)
	mux.HandleFunc("/mission", csrfMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", 405)
			return
		}

		// Limit request body to 1MB to prevent memory exhaustion
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

		mission := r.FormValue("intent")
		if mission == "" {
			http.Error(w, "No intent provided", 400)
			return
		}

		// Prevent concurrent mission execution
		if !atomic.CompareAndSwapInt32(&missionActive, 0, 1) {
			http.Error(w, "Mission already in progress", http.StatusConflict)
			return
		}
		defer atomic.StoreInt32(&missionActive, 0)

		// Set up SSE streaming so status messages reach the dashboard live.
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "Streaming not supported", 500)
			return
		}

		ctx, cancel := context.WithCancel(r.Context())
		defer cancel()

		// Monitor client disconnect to stop mission
		go func() {
			<-ctx.Done()
			cancel()
		}()

		err := onStart(mission, func(status string) {
			defer func() {
				if r := recover(); r != nil {
					fmt.Printf("Warning: panic in mission callback: %v\n", r)
				}
			}()
			select {
			case <-ctx.Done():
				return
			default:
			}
			fmt.Fprintf(w, "data: %s\n\n", status)
			flusher.Flush()
		})

		if err != nil {
			fmt.Fprintf(w, "data: ❌ Misión fallida: %v\n\n", err)
		} else {
			fmt.Fprintf(w, "data: ✅ Misión completada.\n\n")
		}
		flusher.Flush()
	}))

	// Metrics endpoint for PhantomPulse
	mux.HandleFunc("/api/metrics", func(w http.ResponseWriter, r *http.Request) {
		cfgMu.RLock()
		defer cfgMu.RUnlock()
		writeJSON(w, lastMetrics)
	})

	// Health endpoint for Ollama status. Reports ollama_connected so the UI
	// can show the Simulation / Fallback Mode setup banner instead of crashing.
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		cfgMu.RLock()
		endpoint := cfg.OllamaEndpoint
		model := cfg.OllamaModel
		gridDensity := cfg.GridDensity
		cfgMu.RUnlock()

		// SSRF protection: only allow loopback addresses
		if !llm.IsLoopbackURL(endpoint) {
			writeJSON(w, map[string]interface{}{"status": "error", "model": model, "grid_density": gridDensity, "ollama_connected": false, "mode": "simulation"})
			return
		}

		client := http.Client{Timeout: 1 * time.Second}
		resp, err := client.Get(endpoint + "/api/version")
		status := "ok"
		mode := "ai"
		var ollamaVersion string
		if err != nil {
			status = "error"
			mode = "simulation"
		} else {
			defer resp.Body.Close()
			var versionResp struct {
				Version string `json:"version"`
			}
			if json.NewDecoder(resp.Body).Decode(&versionResp) == nil && versionResp.Version != "" {
				ollamaVersion = versionResp.Version
			}
		}
		writeJSON(w, map[string]interface{}{"status": status, "model": model, "ollama_version": ollamaVersion, "grid_density": gridDensity, "ollama_connected": status == "ok", "mode": mode})
	})

	// Hardware profile endpoint for fallback mode indicator
	mux.HandleFunc("/api/hardware", func(w http.ResponseWriter, r *http.Request) {
		cfgMu.RLock()
		defer cfgMu.RUnlock()
		profile := core.DetectHardwareProfile()
		writeJSON(w, map[string]interface{}{"is_weak": profile.IsWeak, "reason": profile.Reason, "total_ram": profile.TotalRAMBytes, "num_cpu": profile.NumCPU, "budget_ms": cfg.FallbackBudgetMs, "fallback_forced": cfg.HardwareFallback})
	})

	// Toggle fallback mode on/off and persist to config
	mux.HandleFunc("/api/fallback/toggle", csrfMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", 405)
			return
		}
		cfgMu.Lock()
		cfg.HardwareFallback = !cfg.HardwareFallback
		cfgMu.Unlock()
		if err := cfg.Save(); err != nil {
			http.Error(w, fmt.Sprintf("Failed to save config: %v", err), 500)
			return
		}
		writeJSON(w, map[string]interface{}{"fallback_active": cfg.HardwareFallback, "budget_ms": cfg.FallbackBudgetMs})
	}))

	// ── Auto-Update Endpoints ──

	// Initialize the updater engine
	updateCfg := updater.DefaultConfig(version)
	updateCfg.AutoUpdate = cfg.AutoUpdateInstall
	updateCfg.Channel = cfg.UpdateChannel
	updateCfg.CheckInterval = time.Duration(cfg.UpdateCheckMinutes) * time.Minute
	updateEngine := updater.New(updateCfg)

	// Check for updates (GET)
	mux.HandleFunc("/api/update/check", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method Not Allowed", 405)
			return
		}
		if updateEngine == nil {
			writeJSON(w, map[string]string{"error": "updater disabled"})
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()
		status := updateEngine.CheckForUpdates(ctx)
		writeJSON(w, status)
	})

	// Apply update (POST)
	mux.HandleFunc("/api/update/apply", csrfMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", 405)
			return
		}
		if updateEngine == nil {
			writeJSON(w, map[string]string{"error": "updater disabled"})
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 120*time.Second)
		defer cancel()
		result := updateEngine.DownloadAndUpdate(ctx)
		writeJSON(w, result)
	}))

	// Toggle auto-update settings (POST)
	mux.HandleFunc("/api/update/config", csrfMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", 405)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1<<10) // 1KB limit
		var req struct {
			Enabled     *bool   `json:"enabled"`
			AutoInstall *bool   `json:"auto_install"`
			Channel     *string `json:"channel"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON", 400)
			return
		}
		cfgMu.Lock()
		if req.Enabled != nil {
			cfg.AutoUpdateEnabled = *req.Enabled
		}
		if req.AutoInstall != nil {
			cfg.AutoUpdateInstall = *req.AutoInstall
		}
		if req.Channel != nil && (*req.Channel == "stable" || *req.Channel == "beta") {
			cfg.UpdateChannel = *req.Channel
		}
		cfgMu.Unlock()
		if err := cfg.Save(); err != nil {
			http.Error(w, fmt.Sprintf("Failed to save config: %v", err), 500)
			return
		}
		cfgMu.RLock()
		writeJSON(w, map[string]interface{}{
			"auto_update_enabled":  cfg.AutoUpdateEnabled,
			"auto_update_install":  cfg.AutoUpdateInstall,
			"update_channel":       cfg.UpdateChannel,
			"update_check_minutes": cfg.UpdateCheckMinutes,
		})
		cfgMu.RUnlock()
	}))

	// Background update checker (runs periodically)
	if cfg.AutoUpdateEnabled && updateEngine != nil {
		go func() {
			// Initial check after 10 seconds
			time.Sleep(10 * time.Second)
			ticker := time.NewTicker(updateCfg.CheckInterval)
			defer ticker.Stop()
			for {
				ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
				status := updateEngine.CheckForUpdates(ctx)
				cancel()
				if status.Available {
					fmt.Printf("\033[1;36m[UPDATE]\033[0m Nueva version disponible: v%s\n", status.LatestVer)
					if status.Mandatory {
						fmt.Println("\033[1;33m[UPDATE]\033[0m Actualizacion obligatoria detectada.")
					}
				}
				<-ticker.C
			}
		}()
	}

	// Resume mission after interruption
	mux.HandleFunc("/api/resume", csrfMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", 405)
			return
		}
		// Reset the machine's interruption state
		m.ResetIntervention()

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "resumed"})
	}))

	// ── Zero-AI Deterministic Endpoints (CORDIC / Ghost Glide) ──
	// POST /api/act and GET /api/grid-preview: pure Grid Vision math + the
	// CORDIC cubic Bezier executor, no Ollama involved.
	registerActEndpoints(mux, cfg, &cfgMu, m)

	// ── Arcade Mode Endpoints (v1.6.0) ──
	// Keep-Alive Ghost (presence micro-arc), 1-Click MCP auto-installer and
	// the Magic Action Recorder — all POST endpoints CSRF protected.
	registerKeepAliveEndpoints(mux, cfg, &cfgMu, m)
	registerMCPEndpoints(mux)
	registerRecordEndpoints(mux, cfg, &cfgMu, m)

	return mux
}

// ShowDashboard launches the Ghost Mode web UI and, when openBrowser is
// true, opens it in the user's default browser right after the HTTP
// listener is ready (rundll32 on Windows, open on macOS, xdg-open on Linux).
func ShowDashboard(version string, cfg *config.AppConfig, m machine.Machine, onStart func(string, func(string)) error, openBrowser bool) {
	handler := NewHandler(version, cfg, m, onStart)

	// Find a free port
	listener, err := net.Listen("tcp", "127.0.0.1:7474")
	if err != nil {
		listener, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			fmt.Println("❌ Cannot start UI server:", err)
			return
		}
	}

	addr := "http://" + listener.Addr().String()
	fmt.Printf("\033[1;32m[UI]\033[0m Ghost Mode UI → %s\n", addr)
	if openBrowser {
		fmt.Println("\033[1;36m[UI]\033[0m Opening the dashboard in your default browser... (pass --no-browser to disable)")
	} else {
		fmt.Println("\033[1;36m[UI]\033[0m Browser auto-launch disabled (--no-browser).")
	}

	// Open the browser only after the listener above is already accepting
	// connections, so the very first page load never hits a refused socket.
	go func() {
		if !openBrowser {
			return
		}
		time.Sleep(500 * time.Millisecond)
		var cmd *exec.Cmd
		switch runtime.GOOS {
		case "windows":
			cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", addr)
		case "darwin":
			cmd = exec.Command("open", addr)
		default: // linux
			cmd = exec.Command("xdg-open", addr)
		}
		if cmd != nil {
			if err := cmd.Start(); err != nil {
				fmt.Printf("Warning: could not open browser: %v\n", err)
			}
		}
	}()

	// Graceful shutdown with signal handling
	srv := &http.Server{
		Handler:        handler,
		ReadTimeout:    10 * time.Second,
		WriteTimeout:   30 * time.Second,
		IdleTimeout:    60 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}
	go func() {
		if err := srv.Serve(listener); err != nil && err != http.ErrServerClosed {
			fmt.Println("❌ UI server error:", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("\n\033[1;33m[UI]\033[0m Shutting down gracefully...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		fmt.Println("❌ UI server forced shutdown:", err)
	}
	fmt.Println("\033[1;32m[UI]\033[0m Server stopped.")
}
