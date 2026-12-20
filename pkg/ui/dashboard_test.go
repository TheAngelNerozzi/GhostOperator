package ui

import (
	"encoding/json"
	"image"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/TheAngelNerozzi/ghostoperator/pkg/config"
)

// stubMachine satisfies machine.Machine without touching the OS.
type stubMachine struct{}

func (stubMachine) Capture() (image.Image, error) { return nil, image.ErrFormat }
func (stubMachine) Move(x, y int) error           { return nil }
func (stubMachine) Click(x, y int) error          { return nil }
func (stubMachine) DoubleClick(x, y int) error    { return nil }
func (stubMachine) Type(text string) error        { return nil }
func (stubMachine) IsInterrupted() bool           { return false }
func (stubMachine) ResetIntervention()            {}

// testConfig builds an offline-safe config for handler tests.
func testConfig() *config.AppConfig {
	return &config.AppConfig{
		OllamaEndpoint:      "http://127.0.0.1:1", // closed port: offline
		OllamaModel:         "moondream",
		GridDensity:         "20x20",
		Hotkey:              "Alt+G",
		PhantomPulseEnabled: true,
		MaxOperationTimeMs:  2500,
		FallbackAutoDetect:  true,
		FallbackBudgetMs:    15000,
		UpdateChannel:       "stable",
		UpdateCheckMinutes:  5,
		AutoUpdateEnabled:   false, // no background updater goroutine in tests
	}
}

func TestRenderIndexInjectsVersionAndCSRF(t *testing.T) {
	rendered := renderIndex("9.9.9-test")
	if strings.Contains(rendered, "{{VERSION}}") || strings.Contains(rendered, "{{CSRF_TOKEN}}") {
		t.Fatal("rendered index still contains template tokens")
	}
	if !strings.Contains(rendered, "v9.9.9-test") {
		t.Fatal("rendered index missing version")
	}
	if !strings.Contains(rendered, csrfToken) {
		t.Fatal("rendered index missing CSRF token")
	}
	if !strings.Contains(rendered, "/assets/styles.css") || !strings.Contains(rendered, "/assets/app.js") {
		t.Fatal("rendered index missing embedded asset links")
	}
	if strings.Contains(rendered, "fonts.googleapis.com") {
		t.Fatal("rendered index must not depend on external fonts")
	}
}

func TestHandlerServesEmbeddedDashboard(t *testing.T) {
	cfg := testConfig()
	handler := NewHandler("9.9.9-test", cfg, stubMachine{}, nil)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET / status = %d, want 200", rec.Code)
	}
	body, _ := io.ReadAll(rec.Body)
	if !strings.Contains(string(body), "Ghost Operator") {
		t.Fatal("dashboard body missing brand")
	}
	if !strings.Contains(string(body), "v9.9.9-test") {
		t.Fatal("dashboard body missing injected version")
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/html") {
		t.Fatalf("Content-Type = %q, want text/html", ct)
	}
	var gotCookie *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == "ghost_csrf" {
			gotCookie = c
			break
		}
	}
	if gotCookie == nil || gotCookie.Value != csrfToken {
		t.Fatalf("ghost_csrf cookie missing or wrong: %v", gotCookie)
	}
}

func TestHandlerServesEmbeddedAssets(t *testing.T) {
	cfg := testConfig()
	handler := NewHandler("test", cfg, stubMachine{}, nil)

	cases := []struct {
		path       string
		contentSub string
	}{
		{"/assets/styles.css", "#setup-banner"},
		{"/assets/app.js", "function updateHealth"},
	}
	for _, tc := range cases {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d, want 200", tc.path, rec.Code)
		}
		body, _ := io.ReadAll(rec.Body)
		if len(body) == 0 {
			t.Fatalf("GET %s returned empty body", tc.path)
		}
		if !strings.Contains(string(body), tc.contentSub) {
			t.Fatalf("GET %s body missing %q", tc.path, tc.contentSub)
		}
	}
}

func TestHandlerUnknownPathIs404(t *testing.T) {
	cfg := testConfig()
	handler := NewHandler("test", cfg, stubMachine{}, nil)

	req := httptest.NewRequest(http.MethodGet, "/nope", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET /nope status = %d, want 404", rec.Code)
	}
}

func TestHealthReportsOllamaDisconnected(t *testing.T) {
	cfg := testConfig()
	handler := NewHandler("test", cfg, stubMachine{}, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/health status = %d, want 200", rec.Code)
	}
	var health map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &health); err != nil {
		t.Fatalf("health not JSON: %v", err)
	}
	if health["status"] != "error" {
		t.Fatalf("status = %v, want error (offline)", health["status"])
	}
	if connected, ok := health["ollama_connected"].(bool); !ok || connected {
		t.Fatalf("ollama_connected = %v, want false", health["ollama_connected"])
	}
	if health["mode"] != "simulation" {
		t.Fatalf("mode = %v, want simulation", health["mode"])
	}
	if health["model"] != "moondream" || health["grid_density"] != "20x20" {
		t.Fatalf("health payload incomplete: %v", health)
	}
}

func TestMissionRejectsMissingOrWrongCSRF(t *testing.T) {
	cfg := testConfig()
	handler := NewHandler("test", cfg, stubMachine{}, nil)

	// Missing CSRF cookie -> 403
	req := httptest.NewRequest(http.MethodPost, "/mission", strings.NewReader("intent=open+browser"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("POST /mission without CSRF status = %d, want 403", rec.Code)
	}

	// CSRF cookie that does not match the submitted token -> 403
	req = httptest.NewRequest(http.MethodPost, "/mission", strings.NewReader("intent=open+browser"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(&http.Cookie{Name: "ghost_csrf", Value: csrfToken})
	req.Header.Set("X-CSRF-Token", "wrong-token")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("POST /mission with wrong CSRF status = %d, want 403", rec.Code)
	}
}

func TestMissionStreamsSSE(t *testing.T) {
	cfg := testConfig()
	messages := []string{}
	onStart := func(mission string, log func(string)) error {
		messages = append(messages, mission)
		log("step 1 ok")
		log("step 2 ok")
		return nil
	}
	handler := NewHandler("test", cfg, stubMachine{}, onStart)

	req := httptest.NewRequest(http.MethodPost, "/mission", strings.NewReader("intent=toggle+dark+mode"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(&http.Cookie{Name: "ghost_csrf", Value: csrfToken})
	req.Header.Set("X-CSRF-Token", csrfToken)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("POST /mission status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/event-stream") {
		t.Fatalf("Content-Type = %q, want text/event-stream", ct)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "data: step 1 ok") || !strings.Contains(body, "data: step 2 ok") {
		t.Fatalf("SSE stream missing mission logs: %q", body)
	}
	if !strings.Contains(body, "data: ✅ Misión completada.") {
		t.Fatalf("SSE stream missing completion line: %q", body)
	}
	if len(messages) != 1 || messages[0] != "toggle dark mode" {
		t.Fatalf("onStart missions = %v", messages)
	}
}

func TestMissionRejectsEmptyIntent(t *testing.T) {
	cfg := testConfig()
	handler := NewHandler("test", cfg, stubMachine{}, nil)

	req := httptest.NewRequest(http.MethodPost, "/mission", strings.NewReader(""))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(&http.Cookie{Name: "ghost_csrf", Value: csrfToken})
	req.Header.Set("X-CSRF-Token", csrfToken)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("POST /mission without intent status = %d, want 400", rec.Code)
	}
}

// ── Zero-AI Deterministic Endpoints (/api/act, /api/grid-preview) ──

// recordingMachine satisfies machine.Machine and records every action so the
// deterministic execution can be asserted without touching the OS.
type recordingMachine struct {
	mu           sync.Mutex
	capture      image.Image // nil => capture fails (headless stub)
	moves        int
	clicks       int
	double       int
	typed        []string
	lastX, lastY int
}

func newRecordingMachine(withScreen bool) *recordingMachine {
	rm := &recordingMachine{}
	if withScreen {
		rm.capture = image.NewRGBA(image.Rect(0, 0, 1920, 1080))
	}
	return rm
}

func (r *recordingMachine) Capture() (image.Image, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.capture == nil {
		return nil, image.ErrFormat
	}
	return r.capture, nil
}
func (r *recordingMachine) Move(x, y int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.moves++
	r.lastX, r.lastY = x, y
	return nil
}
func (r *recordingMachine) Click(x, y int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.clicks++
	r.lastX, r.lastY = x, y
	return nil
}
func (r *recordingMachine) DoubleClick(x, y int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.double++
	r.lastX, r.lastY = x, y
	return nil
}
func (r *recordingMachine) Type(text string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.typed = append(r.typed, text)
	return nil
}
func (r *recordingMachine) IsInterrupted() bool { return false }
func (r *recordingMachine) ResetIntervention()  {}

// actRequest builds a POST /api/act request with valid double-submit CSRF.
func actRequest(t *testing.T, body string) *http.Request {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/act", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "ghost_csrf", Value: csrfToken})
	req.Header.Set("X-CSRF-Token", csrfToken)
	return req
}

func TestActRejectsMissingOrWrongCSRF(t *testing.T) {
	cfg := testConfig()
	handler := NewHandler("test", cfg, newRecordingMachine(false), nil)

	// Missing CSRF cookie -> 403
	req := httptest.NewRequest(http.MethodPost, "/api/act",
		strings.NewReader(`{"cell":"J14","action":"click"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("POST /api/act without CSRF status = %d, want 403", rec.Code)
	}

	// CSRF cookie that does not match the submitted token -> 403
	req = httptest.NewRequest(http.MethodPost, "/api/act",
		strings.NewReader(`{"cell":"J14","action":"click"}`))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "ghost_csrf", Value: csrfToken})
	req.Header.Set("X-CSRF-Token", "wrong-token")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("POST /api/act with wrong CSRF status = %d, want 403", rec.Code)
	}
}

func TestActExecutesDeterministicAction(t *testing.T) {
	cfg := testConfig()
	rm := newRecordingMachine(false)
	handler := NewHandler("test", cfg, rm, nil)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, actRequest(t, `{"x":500,"y":300,"action":"click","profile":"stealth"}`))

	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/act status = %d, want 200 (body: %s)", rec.Code, rec.Body.String())
	}
	var res struct {
		Status     string `json:"status"`
		Action     string `json:"action"`
		Profile    string `json:"profile"`
		X          int    `json:"x"`
		Y          int    `json:"y"`
		Steps      int    `json:"steps"`
		DurationMs int64  `json:"duration_ms"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("act response not JSON: %v", err)
	}
	if res.Status != "success" {
		t.Fatalf("act status = %q, want success (message: %s)", res.Status, rec.Body.String())
	}
	if res.Action != "click" || res.Profile != "stealth" {
		t.Fatalf("act echoed action=%q profile=%q, want click/stealth", res.Action, res.Profile)
	}
	if res.X != 500 || res.Y != 300 {
		t.Fatalf("act target = (%d,%d), want (500,300)", res.X, res.Y)
	}
	if res.Steps < 8 {
		t.Fatalf("CORDIC path too short: %d waypoints, want >= 8", res.Steps)
	}
	rm.mu.Lock()
	defer rm.mu.Unlock()
	if rm.clicks != 1 {
		t.Fatalf("clicks = %d, want exactly 1", rm.clicks)
	}
	if rm.moves < res.Steps-1 {
		t.Fatalf("moves = %d, want at least one per Bezier waypoint (%d)", rm.moves, res.Steps-1)
	}
	if rm.lastX != 500 || rm.lastY != 300 {
		t.Fatalf("final position = (%d,%d), want (500,300)", rm.lastX, rm.lastY)
	}
}

func TestActCellResolvesViaGridVisionMath(t *testing.T) {
	cfg := testConfig()
	rm := newRecordingMachine(true) // 1920x1080 screen, grid 20x20
	handler := NewHandler("test", cfg, rm, nil)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, actRequest(t, `{"cell":"J14","action":"click"}`))

	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/act status = %d, want 200 (body: %s)", rec.Code, rec.Body.String())
	}
	var res struct {
		Status  string `json:"status"`
		Cell    string `json:"cell"`
		X       int    `json:"x"`
		Y       int    `json:"y"`
		ScreenW int    `json:"screen_w"`
		Grid    string `json:"grid"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("act response not JSON: %v", err)
	}
	if res.Status != "success" || res.Cell != "J14" {
		t.Fatalf("act status=%q cell=%q, want success/J14", res.Status, res.Cell)
	}
	// J = column 10 (1-based) of 20 -> center ~ (10/20)*1920 = 960
	// row 14 of 20 -> center ~ (14/20)*1080 = 756
	if res.ScreenW != 1920 || res.Grid != "20x20" {
		t.Fatalf("screen/grid metadata wrong: %+v", res)
	}
	if res.X < 900 || res.X > 1020 || res.Y < 700 || res.Y > 810 {
		t.Fatalf("cell J14 mapped to (%d,%d), want ~ (960,756)", res.X, res.Y)
	}
}

func TestActRejectsInvalidInput(t *testing.T) {
	cfg := testConfig()
	handler := NewHandler("test", cfg, newRecordingMachine(true), nil)

	cases := []struct {
		name string
		body string
	}{
		{"invalid cell", `{"cell":"ZZ999999","action":"click"}`},
		{"unknown action", `{"x":1,"y":2,"action":"format_disk"}`},
		{"type without text", `{"x":1,"y":2,"action":"type"}`},
		{"no target", `{"action":"click"}`},
		{"negative coords", `{"x":-5,"y":2,"action":"click"}`},
		{"unknown profile", `{"x":1,"y":2,"action":"click","profile":"warp"}`},
	}
	for _, tc := range cases {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, actRequest(t, tc.body))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("%s: status = %d, want 400 (body: %s)", tc.name, rec.Code, rec.Body.String())
		}
	}
}

func TestActTypeExecutesTyping(t *testing.T) {
	cfg := testConfig()
	rm := newRecordingMachine(false)
	handler := NewHandler("test", cfg, rm, nil)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, actRequest(t, `{"x":100,"y":100,"action":"type","text":"ghost operator online","profile":"fast"}`))

	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/act status = %d, want 200 (body: %s)", rec.Code, rec.Body.String())
	}
	var res struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("act response not JSON: %v", err)
	}
	if res.Status != "success" {
		t.Fatalf("type status = %q, want success", res.Status)
	}
	rm.mu.Lock()
	defer rm.mu.Unlock()
	if len(rm.typed) != 1 || rm.typed[0] != "ghost operator online" {
		t.Fatalf("typed = %v, want [ghost operator online]", rm.typed)
	}
}

func TestGridPreviewReturnsBase64Frame(t *testing.T) {
	cfg := testConfig()

	t.Run("diagnostic fallback on headless capture", func(t *testing.T) {
		handler := NewHandler("test", cfg, newRecordingMachine(false), nil)
		req := httptest.NewRequest(http.MethodGet, "/api/grid-preview", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /api/grid-preview status = %d, want 200", rec.Code)
		}
		var res struct {
			Mode  string `json:"mode"`
			Image string `json:"image"`
			Rows  int    `json:"rows"`
			Cols  int    `json:"cols"`
			Width int    `json:"width"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
			t.Fatalf("grid-preview response not JSON: %v", err)
		}
		if res.Mode != "diagnostic" {
			t.Fatalf("mode = %q, want diagnostic on headless capture", res.Mode)
		}
		if !strings.HasPrefix(res.Image, "data:image/jpeg;base64,") {
			t.Fatalf("image missing base64 JPEG data URI prefix")
		}
		if len(res.Image) < 1000 {
			t.Fatalf("image suspiciously small: %d bytes", len(res.Image))
		}
		if res.Rows != 20 || res.Cols != 20 || res.Width != 1280 {
			t.Fatalf("grid metadata wrong: %+v", res)
		}
	})

	t.Run("live frame with screen", func(t *testing.T) {
		handler := NewHandler("test", cfg, newRecordingMachine(true), nil)
		req := httptest.NewRequest(http.MethodGet, "/api/grid-preview", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /api/grid-preview status = %d, want 200", rec.Code)
		}
		var res struct {
			Mode  string `json:"mode"`
			Image string `json:"image"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
			t.Fatalf("grid-preview response not JSON: %v", err)
		}
		if res.Mode != "live" {
			t.Fatalf("mode = %q, want live when capture works", res.Mode)
		}
		if !strings.HasPrefix(res.Image, "data:image/jpeg;base64,") {
			t.Fatalf("live image missing base64 JPEG data URI prefix")
		}
	})
}
