package mcp

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/TheAngelNerozzi/ghostoperator/pkg/config"
)

// fakeMachine is a deterministic machine.Machine used to exercise the MCP
// tools without a real display or OS input stack.
type fakeMachine struct {
	img        *image.RGBA
	captureErr error
	moveErr    error
	clickErr   error

	moves  []image.Point
	clicks []image.Point
	types  []string
}

func newFakeMachine() *fakeMachine {
	img := image.NewRGBA(image.Rect(0, 0, 320, 240))
	img.Set(160, 120, color.RGBA{R: 200, G: 100, B: 50, A: 255})
	return &fakeMachine{img: img}
}

func (f *fakeMachine) Capture() (image.Image, error) {
	if f.captureErr != nil {
		return nil, f.captureErr
	}
	return f.img, nil
}

func (f *fakeMachine) Move(x, y int) error {
	if f.moveErr != nil {
		return f.moveErr
	}
	f.moves = append(f.moves, image.Point{X: x, Y: y})
	return nil
}

func (f *fakeMachine) Click(x, y int) error {
	if f.clickErr != nil {
		return f.clickErr
	}
	f.clicks = append(f.clicks, image.Point{X: x, Y: y})
	return nil
}

func (f *fakeMachine) DoubleClick(x, y int) error {
	f.clicks = append(f.clicks, image.Point{X: x, Y: y})
	return nil
}

func (f *fakeMachine) Type(text string) error {
	f.types = append(f.types, text)
	return nil
}

func (f *fakeMachine) IsInterrupted() bool { return false }
func (f *fakeMachine) ResetIntervention()  {}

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
	}
}

// serveRound feeds one JSON-RPC request through the full Serve loop and
// returns the decoded response.
func serveRound(t *testing.T, s *Server, request string) map[string]interface{} {
	t.Helper()
	var out bytes.Buffer
	in := strings.NewReader(request + "\n")
	if err := s.Serve(in, &out, nil); err != nil {
		t.Fatalf("Serve returned error: %v", err)
	}
	line := strings.TrimSpace(out.String())
	if line == "" {
		t.Fatalf("expected a response, got none (raw=%q)", out.String())
	}
	var resp map[string]interface{}
	if err := json.Unmarshal([]byte(line), &resp); err != nil {
		t.Fatalf("response is not valid JSON: %v (raw=%q)", err, line)
	}
	return resp
}

// callTool runs tools/call against the server and returns the first text
// content payload decoded as JSON.
func callTool(t *testing.T, s *Server, name string, args map[string]interface{}) (map[string]interface{}, bool) {
	t.Helper()
	params := map[string]interface{}{"name": name, "arguments": args}
	raw, _ := json.Marshal(params)
	req := `{"jsonrpc":"2.0","id":42,"method":"tools/call","params":` + string(raw) + `}`
	resp := serveRound(t, s, req)

	if resp["error"] != nil {
		t.Fatalf("tools/call returned RPC error: %v", resp["error"])
	}
	result, ok := resp["result"].(map[string]interface{})
	if !ok {
		t.Fatalf("tools/call result missing: %v", resp)
	}
	content, ok := result["content"].([]interface{})
	if !ok || len(content) == 0 {
		t.Fatalf("tools/call content missing: %v", result)
	}
	first := content[0].(map[string]interface{})
	if first["type"] != "text" {
		t.Fatalf("expected text content, got %v", first["type"])
	}
	var payload map[string]interface{}
	if err := json.Unmarshal([]byte(first["text"].(string)), &payload); err != nil {
		t.Fatalf("tool text payload is not JSON: %v (raw=%v)", err, first["text"])
	}
	isError, _ := result["isError"].(bool)
	return payload, isError
}

func TestInitializeHandshake(t *testing.T) {
	s := NewServer("1.5.0-alpha", testConfig(), newFakeMachine(), nil)
	resp := serveRound(t, s, `{"jsonrpc":"2.0","id":1,"method":"initialize"}`)

	if got := resp["jsonrpc"]; got != "2.0" {
		t.Fatalf("jsonrpc = %v, want 2.0", got)
	}
	result := resp["result"].(map[string]interface{})
	if result["protocolVersion"] != ProtocolVersion {
		t.Fatalf("protocolVersion = %v, want %s", result["protocolVersion"], ProtocolVersion)
	}
	info := result["serverInfo"].(map[string]interface{})
	if info["name"] != "ghostoperator" {
		t.Fatalf("serverInfo.name = %v", info["name"])
	}
	if info["version"] != "1.5.0-alpha" {
		t.Fatalf("serverInfo.version = %v", info["version"])
	}
	caps := result["capabilities"].(map[string]interface{})
	if _, ok := caps["tools"]; !ok {
		t.Fatalf("capabilities.tools missing: %v", caps)
	}
}

func TestToolsListExposesTwoTools(t *testing.T) {
	s := NewServer("test", testConfig(), newFakeMachine(), nil)
	resp := serveRound(t, s, `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`)

	result := resp["result"].(map[string]interface{})
	tools := result["tools"].([]interface{})
	if len(tools) != 2 {
		t.Fatalf("expected 2 tools, got %d", len(tools))
	}
	names := map[string]bool{}
	for _, raw := range tools {
		tl := raw.(map[string]interface{})
		names[tl["name"].(string)] = true
		schema := tl["inputSchema"].(map[string]interface{})
		if schema["type"] != "object" {
			t.Fatalf("tool %s inputSchema.type = %v", tl["name"], schema["type"])
		}
	}
	if !names[ToolVisualInspectAndAct] || !names[ToolGetVisualStatus] {
		t.Fatalf("missing expected tools, got %v", names)
	}

	// visual_inspect_and_act requires intent
	first := tools[0].(map[string]interface{})
	schema := first["inputSchema"].(map[string]interface{})
	required := schema["required"].([]interface{})
	if len(required) != 1 || required[0] != "intent" {
		t.Fatalf("visual_inspect_and_act required = %v, want [intent]", required)
	}
}

func TestGetVisualStatusTool(t *testing.T) {
	s := NewServer("test", testConfig(), newFakeMachine(), nil)
	payload, isErr := callTool(t, s, ToolGetVisualStatus, map[string]interface{}{})

	if isErr {
		t.Fatalf("get_visual_status reported tool error: %v", payload)
	}
	if payload["mode"] != "simulation" {
		t.Fatalf("mode = %v, want simulation (offline)", payload["mode"])
	}
	if v, ok := payload["ollama_connected"].(bool); !ok || v {
		t.Fatalf("ollama_connected = %v, want false", payload["ollama_connected"])
	}
	if payload["grid_density"] != "20x20" {
		t.Fatalf("grid_density = %v", payload["grid_density"])
	}
	screen := payload["screen"].(map[string]interface{})
	if screen["width"].(float64) != 320 || screen["height"].(float64) != 240 {
		t.Fatalf("screen = %v, want 320x240", screen)
	}
	hw := payload["hardware"].(map[string]interface{})
	for _, key := range []string{"total_ram_bytes", "num_cpu", "is_weak"} {
		if _, ok := hw[key]; !ok {
			t.Fatalf("hardware.%s missing: %v", key, hw)
		}
	}
}

func TestVisualInspectSimulationMode(t *testing.T) {
	fm := newFakeMachine()
	s := NewServer("test", testConfig(), fm, nil) // Vision nil -> simulation

	payload, isErr := callTool(t, s, ToolVisualInspectAndAct, map[string]interface{}{
		"intent":       "the search box",
		"grid_density": "8x8",
	})

	if isErr {
		t.Fatalf("simulation tool call reported error: %v", payload)
	}
	if payload["mode"] != "simulation" {
		t.Fatalf("mode = %v, want simulation", payload["mode"])
	}
	if payload["ollama_connected"] != false {
		t.Fatalf("ollama_connected = %v, want false", payload["ollama_connected"])
	}
	if payload["grid"] != "8x8" {
		t.Fatalf("grid = %v, want 8x8 (override)", payload["grid"])
	}
	if payload["screen"] != "320x240" {
		t.Fatalf("screen = %v, want 320x240", payload["screen"])
	}
	if len(fm.clicks) != 0 || len(fm.moves) != 0 {
		t.Fatalf("simulation mode must not act: clicks=%v moves=%v", fm.clicks, fm.moves)
	}

	// Telemetry recorded for get_visual_status
	status, isErr2 := callTool(t, s, ToolGetVisualStatus, map[string]interface{}{})
	if isErr2 {
		t.Fatalf("get_visual_status error: %v", status)
	}
	last, ok := status["last_mission"].(map[string]interface{})
	if !ok {
		t.Fatalf("last_mission telemetry missing: %v", status)
	}
	if last["tool"] != ToolVisualInspectAndAct || last["status"] != "simulation" {
		t.Fatalf("last_mission = %v", last)
	}
}

func TestVisualInspectCaptureError(t *testing.T) {
	fm := newFakeMachine()
	fm.captureErr = errFakeCapture{}
	s := NewServer("test", testConfig(), fm, nil)

	params := map[string]interface{}{"name": ToolVisualInspectAndAct, "arguments": map[string]interface{}{"intent": "x"}}
	raw, _ := json.Marshal(params)
	resp := serveRound(t, s, `{"jsonrpc":"2.0","id":42,"method":"tools/call","params":`+string(raw)+`}`)

	result := resp["result"].(map[string]interface{})
	if isError, _ := result["isError"].(bool); !isError {
		t.Fatalf("expected isError=true, got %v", result)
	}
	content := result["content"].([]interface{})[0].(map[string]interface{})
	if text := content["text"].(string); !strings.Contains(text, "capture failed") {
		t.Fatalf("error text = %q, want capture failure", text)
	}
	if len(fm.clicks) != 0 {
		t.Fatalf("failed capture must not click: %v", fm.clicks)
	}
}

// errFakeCapture is the sentinel capture error used in tests.
type errFakeCapture struct{}

func (errFakeCapture) Error() string { return "no active displays found" }

func TestUnknownMethodReturnsRPCError(t *testing.T) {
	s := NewServer("test", testConfig(), newFakeMachine(), nil)
	resp := serveRound(t, s, `{"jsonrpc":"2.0","id":7,"method":"no/suchMethod"}`)

	errObj := resp["error"].(map[string]interface{})
	if errObj["code"].(float64) != codeMethodNotFound {
		t.Fatalf("error code = %v, want %d", errObj["code"], codeMethodNotFound)
	}
	if id, ok := resp["id"].(float64); !ok || id != 7 {
		t.Fatalf("id = %v, want 7", resp["id"])
	}
}

func TestParseErrorAndRecovery(t *testing.T) {
	s := NewServer("test", testConfig(), newFakeMachine(), nil)
	var out bytes.Buffer
	in := strings.NewReader("{definitely not json\n" +
		`{"jsonrpc":"2.0","id":9,"method":"ping"}` + "\n")
	if err := s.Serve(in, &out, nil); err != nil {
		t.Fatalf("Serve error: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 responses (parse error + ping), got %d: %q", len(lines), out.String())
	}
	var parseResp map[string]interface{}
	if err := json.Unmarshal([]byte(lines[0]), &parseResp); err != nil {
		t.Fatalf("first line not JSON: %v", err)
	}
	errObj := parseResp["error"].(map[string]interface{})
	if errObj["code"].(float64) != codeParseError {
		t.Fatalf("parse error code = %v, want %d", errObj["code"], codeParseError)
	}
	var pingResp map[string]interface{}
	if err := json.Unmarshal([]byte(lines[1]), &pingResp); err != nil {
		t.Fatalf("second line not JSON: %v", err)
	}
	if pingResp["result"] == nil {
		t.Fatalf("ping result missing: %v", pingResp)
	}
}

func TestNotificationProducesNoResponse(t *testing.T) {
	s := NewServer("test", testConfig(), newFakeMachine(), nil)
	var out bytes.Buffer
	in := strings.NewReader(
		`{"jsonrpc":"2.0","method":"notifications/initialized"}` + "\n" +
			`{"jsonrpc":"2.0","id":11,"method":"ping"}` + "\n")
	if err := s.Serve(in, &out, nil); err != nil {
		t.Fatalf("Serve error: %v", err)
	}
	got := strings.TrimSpace(out.String())
	if strings.Count(got, "\n") != 0 {
		t.Fatalf("notification must not produce a response, got: %q", got)
	}
	var resp map[string]interface{}
	if err := json.Unmarshal([]byte(got), &resp); err != nil {
		t.Fatalf("ping response not JSON: %v", err)
	}
	if resp["id"].(float64) != 11 {
		t.Fatalf("ping id = %v, want 11", resp["id"])
	}
}

func TestPingAndShutdown(t *testing.T) {
	s := NewServer("test", testConfig(), newFakeMachine(), nil)
	resp := serveRound(t, s, `{"jsonrpc":"2.0","id":3,"method":"ping"}`)
	if resp["result"] == nil {
		t.Fatalf("ping result missing: %v", resp)
	}

	// EOF on input closes the server cleanly.
	var out bytes.Buffer
	if err := s.Serve(strings.NewReader(""), &out, nil); err != nil {
		t.Fatalf("Serve on EOF returned error: %v", err)
	}
}
