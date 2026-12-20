package ui

import (
	"encoding/json"
	"image"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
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
