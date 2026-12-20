package ui

// v1.6.0 Arcade endpoints tests: Keep-Alive Ghost, 1-Click MCP installer,
// Magic Action Recorder endpoints and the English-by-default Arcade render.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/TheAngelNerozzi/ghostoperator/internal/record"
	"github.com/TheAngelNerozzi/ghostoperator/pkg/config"
)

// arcadeRequest builds a POST request with valid double-submit CSRF.
func arcadeRequest(t *testing.T, path, body string) *http.Request {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "ghost_csrf", Value: csrfToken})
	req.Header.Set("X-CSRF-Token", csrfToken)
	return req
}

func TestKeepAliveToggleAndMicroArc(t *testing.T) {
	old := keepAliveInterval
	keepAliveInterval = 20 * time.Millisecond
	defer func() { keepAliveInterval = old }()

	cfg := testConfig()
	rm := newRecordingMachine(true) // 1920x1080 screen
	handler := NewHandler("test", cfg, rm, nil)

	// CSRF enforcement first.
	req := httptest.NewRequest(http.MethodPost, "/api/keepalive", strings.NewReader(`{"enabled":true}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("POST /api/keepalive without CSRF = %d, want 403", rec.Code)
	}

	// Enable.
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, arcadeRequest(t, "/api/keepalive", `{"enabled":true}`))
	if rec.Code != http.StatusOK {
		t.Fatalf("enable status = %d, want 200", rec.Code)
	}
	var st struct {
		Enabled  bool  `json:"enabled"`
		ElapsedS int64 `json:"elapsed_s"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &st); err != nil || !st.Enabled {
		t.Fatalf("enable response = %s (%v)", rec.Body.String(), err)
	}

	// The micro-arc loop should move the cursor within a few intervals.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		rm.mu.Lock()
		moves := rm.moves
		rm.mu.Unlock()
		if moves > 0 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	rm.mu.Lock()
	moves := rm.moves
	rm.mu.Unlock()
	if moves == 0 {
		t.Fatal("keep-alive emitted no cursor micro-arc moves")
	}

	// Status endpoint reflects the running session.
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/keepalive/status", nil))
	if err := json.Unmarshal(rec.Body.Bytes(), &st); err != nil || !st.Enabled {
		t.Fatalf("status response = %s (%v)", rec.Body.String(), err)
	}

	// Disable.
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, arcadeRequest(t, "/api/keepalive", `{"enabled":false}`))
	var off struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &off); err != nil || off.Enabled {
		t.Fatalf("disable response = %s (%v)", rec.Body.String(), err)
	}
}

// isolateConfigEnv points the OS config directories at a temp dir.
func isolateConfigEnv(t *testing.T) string {
	t.Helper()
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmp) // linux os.UserConfigDir
	t.Setenv("HOME", tmp)            // linux os.UserHomeDir
	t.Setenv("AppData", tmp)         // windows os.UserConfigDir
	return tmp
}

func TestMCPInstallUpdatesExistingConfig(t *testing.T) {
	isolateConfigEnv(t)
	cfgDir := os.Getenv("XDG_CONFIG_HOME")
	claudeDir := filepath.Join(cfgDir, "Claude")
	if err := os.MkdirAll(claudeDir, 0700); err != nil {
		t.Fatal(err)
	}
	claudeCfg := filepath.Join(claudeDir, "claude_desktop_config.json")
	original := `{"mcpServers":{"existing-server":{"command":"node","args":["x.js"]}},"theme":"dark"}`
	if err := os.WriteFile(claudeCfg, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}

	handler := NewHandler("test", testConfig(), newRecordingMachine(false), nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, arcadeRequest(t, "/api/mcp/install", `{}`))
	if rec.Code != http.StatusOK {
		t.Fatalf("install status = %d, want 200 (body: %s)", rec.Code, rec.Body.String())
	}
	var res struct {
		Status  string `json:"status"`
		Targets []struct {
			App    string `json:"app"`
			Action string `json:"action"`
			Backup string `json:"backup"`
			Error  string `json:"error"`
		} `json:"targets"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("response not JSON: %v", err)
	}
	if res.Status != "installed" {
		t.Fatalf("status = %q, want installed (%s)", res.Status, rec.Body.String())
	}

	// The existing config must be preserved + ghostoperator injected.
	data, err := os.ReadFile(claudeCfg)
	if err != nil {
		t.Fatal(err)
	}
	var parsed map[string]interface{}
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("resulting config is not valid JSON: %v", err)
	}
	if parsed["theme"] != "dark" {
		t.Fatal("existing top-level keys were not preserved")
	}
	servers := parsed["mcpServers"].(map[string]interface{})
	if _, ok := servers["existing-server"]; !ok {
		t.Fatal("existing MCP server entry was lost")
	}
	ghost, ok := servers["ghostoperator"].(map[string]interface{})
	if !ok {
		t.Fatal("ghostoperator entry missing")
	}
	if ghost["command"] == "" {
		t.Fatal("ghostoperator command empty")
	}

	// A backup of the original file must exist.
	foundBackup := false
	entries, _ := os.ReadDir(claudeDir)
	for _, e := range entries {
		if strings.Contains(e.Name(), ".ghost-backup-") {
			foundBackup = true
			raw, _ := os.ReadFile(filepath.Join(claudeDir, e.Name()))
			if string(raw) != original {
				t.Fatal("backup content differs from the original file")
			}
		}
	}
	if !foundBackup {
		t.Fatal("no .ghost-backup file created")
	}
}

func TestMCPInstallCreatesCursorConfigWhenNothingExists(t *testing.T) {
	isolateConfigEnv(t)

	handler := NewHandler("test", testConfig(), newRecordingMachine(false), nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, arcadeRequest(t, "/api/mcp/install", `{}`))
	if rec.Code != http.StatusOK {
		t.Fatalf("install status = %d, want 200", rec.Code)
	}
	var res struct {
		Status  string `json:"status"`
		Targets []struct {
			App    string `json:"app"`
			Action string `json:"action"`
		} `json:"targets"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("response not JSON: %v", err)
	}
	if res.Status != "installed" {
		t.Fatalf("status = %q, want installed (fresh cursor config)", res.Status)
	}
	created := false
	for _, tg := range res.Targets {
		if tg.App == "cursor" && tg.Action == "created" {
			created = true
		}
	}
	if !created {
		t.Fatalf("cursor config not created: %+v", res.Targets)
	}
	home := os.Getenv("HOME")
	data, err := os.ReadFile(filepath.Join(home, ".cursor", "mcp.json"))
	if err != nil {
		t.Fatalf("cursor mcp.json missing: %v", err)
	}
	var parsed map[string]interface{}
	if json.Unmarshal(data, &parsed) != nil {
		t.Fatal("created cursor config is not valid JSON")
	}
	servers := parsed["mcpServers"].(map[string]interface{})
	if _, ok := servers["ghostoperator"]; !ok {
		t.Fatal("ghostoperator entry missing in created config")
	}
}

func TestRecordEndpointsLifecycle(t *testing.T) {
	isolateConfigEnv(t)
	handler := NewHandler("test", testConfig(), newRecordingMachine(false), nil)

	// CSRF enforcement.
	req := httptest.NewRequest(http.MethodPost, "/api/record/start", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("POST /api/record/start without CSRF = %d, want 403", rec.Code)
	}

	// Start recording.
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, arcadeRequest(t, "/api/record/start", `{"name":"My Demo Mission!"}`))
	var startRes struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &startRes); err != nil || startRes.Status != "recording" {
		t.Fatalf("start = %s", rec.Body.String())
	}

	// Status shows a running session.
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/record/status", nil))
	var st struct {
		Recording bool `json:"recording"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &st); err != nil || !st.Recording {
		t.Fatalf("status = %s", rec.Body.String())
	}

	// Double start must be rejected.
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, arcadeRequest(t, "/api/record/start", `{}`))
	if rec.Code != http.StatusOK {
		t.Fatalf("double start returned %d, want 200 with status error", rec.Code)
	}
	var dbl struct {
		Status string `json:"status"`
	}
	json.Unmarshal(rec.Body.Bytes(), &dbl)
	if dbl.Status != "error" {
		t.Fatalf("double start status = %q, want error", dbl.Status)
	}

	// Stop: headless stub poller captured zero clicks -> graceful empty result.
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, arcadeRequest(t, "/api/record/stop", `{}`))
	var stopRes struct {
		Status  string `json:"status"`
		Mission string `json:"mission"`
		Steps   int    `json:"steps"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &stopRes); err != nil {
		t.Fatalf("stop response not JSON: %v", err)
	}
	if stopRes.Status != "empty" {
		t.Fatalf("stop status = %q (%s), want empty on headless stub", stopRes.Status, rec.Body.String())
	}
	if stopRes.Mission != "My Demo Mission" { // sanitized
		t.Fatalf("mission name = %q, want sanitized name", stopRes.Mission)
	}

	// Status back to idle.
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/record/status", nil))
	json.Unmarshal(rec.Body.Bytes(), &st)
	if st.Recording {
		t.Fatal("recording still flagged after stop")
	}

	// List + play + delete round trip with a pre-seeded mission.
	dir := missionDirForTest(t)
	seed := &record.Mission{
		Name:       "Seed Mission",
		CreatedAt:  time.Now(),
		DurationMs: 900,
		Steps:      []record.Step{{X: 500, Y: 400, DelayMs: 0}, {X: 600, Y: 500, DelayMs: 100}},
	}
	if err := record.SaveMission(dir, seed); err != nil {
		t.Fatalf("seed save failed: %v", err)
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/record/list", nil))
	var listRes struct {
		Missions []record.MissionInfo `json:"missions"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &listRes); err != nil {
		t.Fatalf("list not JSON: %v", err)
	}
	if len(listRes.Missions) != 1 || listRes.Missions[0].Name != "Seed Mission" || listRes.Missions[0].Steps != 2 {
		t.Fatalf("list = %+v", listRes.Missions)
	}

	// Play the seeded mission (turbo for a fast test).
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, arcadeRequest(t, "/api/record/play", `{"name":"Seed Mission","speed":"turbo"}`))
	var playRes struct {
		Status  string `json:"status"`
		Summary struct {
			OK    int `json:"ok"`
			Total int `json:"total_steps"`
		} `json:"summary"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &playRes); err != nil {
		t.Fatalf("play response not JSON: %v", err)
	}
	if playRes.Status != "success" || playRes.Summary.OK != 2 || playRes.Summary.Total != 2 {
		t.Fatalf("play = %s", rec.Body.String())
	}

	// Delete.
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, arcadeRequest(t, "/api/record/delete", `{"name":"Seed Mission"}`))
	var delRes struct {
		Status string `json:"status"`
	}
	json.Unmarshal(rec.Body.Bytes(), &delRes)
	if delRes.Status != "deleted" {
		t.Fatalf("delete = %s", rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/record/list", nil))
	json.Unmarshal(rec.Body.Bytes(), &listRes)
	if len(listRes.Missions) != 0 {
		t.Fatal("mission still listed after delete")
	}
}

// missionDirForTest returns the isolated missions dir (config env already
// isolated by the caller).
func missionDirForTest(t *testing.T) string {
	t.Helper()
	return config.MissionsDir()
}

func TestArcadeDefaultEnglishRender(t *testing.T) {
	handler := NewHandler("test", testConfig(), stubMachine{}, nil)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	body := rec.Body.String()

	// English is the strict default: the raw markup ships EN strings and the
	// <html lang> attribute is en.
	if !strings.Contains(body, "Ghost Ready!") {
		t.Fatal("arcade hero missing default English title")
	}
	if !strings.Contains(body, "Stay Awake Mode") || !strings.Contains(body, "Connect to Claude / Cursor") {
		t.Fatal("magic mission cards missing in default English render")
	}
	if !strings.Contains(body, "Record My Moves") {
		t.Fatal("Magic Action Recorder missing in default English render")
	}
	if !strings.Contains(body, "Arcade") {
		t.Fatal("UX mode toggle missing")
	}
	if !strings.Contains(body, "Take the 30-second tour") || !strings.Contains(body, "Let me explore") {
		t.Fatal("welcome splash actions missing")
	}
	for _, marker := range []string{"id=\"arcade-view\"", "id=\"pro-view\"", "id=\"welcome-splash\"", "id=\"tour-overlay\"", "id=\"ka-toggle\"", "id=\"play-img\"", "id=\"missions-grid\""} {
		if !strings.Contains(body, marker) {
			t.Fatalf("arcade markup marker missing: %s", marker)
		}
	}
	if strings.Contains(body, "{{VERSION}}") || strings.Contains(body, "{{CSRF_TOKEN}}") {
		t.Fatal("template tokens leaked into rendered page")
	}
}
