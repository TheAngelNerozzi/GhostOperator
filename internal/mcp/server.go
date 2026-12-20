// Package mcp implements a native Model Context Protocol (MCP) server for
// GhostOperator, speaking JSON-RPC 2.0 over os.Stdin/os.Stdout with
// newline-delimited messages, as used by Claude Code, Cursor and Windsurf.
//
// Protocol contract:
//   - Every JSON-RPC response is written to the provided protocol writer
//     (the process real stdout) as a single line, never interleaved with logs.
//   - All diagnostics/logs go to the provided log writer (os.Stderr).
//   - cmd/ghost redirects the process-wide os.Stdout to os.Stderr before
//     starting this loop, so no library can corrupt the protocol stream.
package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/TheAngelNerozzi/ghostoperator/internal/core"
	"github.com/TheAngelNerozzi/ghostoperator/internal/llm"
	"github.com/TheAngelNerozzi/ghostoperator/internal/machine"
	"github.com/TheAngelNerozzi/ghostoperator/internal/vision"
	"github.com/TheAngelNerozzi/ghostoperator/pkg/config"
)

// ProtocolVersion is the MCP protocol version this server implements.
const ProtocolVersion = "2024-11-05"

// JSON-RPC 2.0 error codes used by this server.
const (
	codeParseError     = -32700
	codeMethodNotFound = -32601
	codeInvalidParams  = -32602
	codeInternalError  = -32603
)

// Tool names exposed by the server.
const (
	ToolVisualInspectAndAct = "visual_inspect_and_act"
	ToolGetVisualStatus     = "get_visual_status"
)

// toolCallTimeout bounds a single tools/call execution (VLM inference on weak
// hardware can legitimately take up to the fallback budget of 15s).
const toolCallTimeout = 60 * time.Second

// rpcRequest is the incoming JSON-RPC 2.0 envelope.
type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

// rpcError is a JSON-RPC 2.0 error object.
type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// rpcResponse is the outgoing JSON-RPC 2.0 envelope.
type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

// toolCallParams is the MCP "tools/call" request parameters.
type toolCallParams struct {
	Name      string                 `json:"name"`
	Arguments map[string]interface{} `json:"arguments"`
}

// contentItem is the MCP content block returned by tools/call.
type contentItem struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// toolCallResult is the MCP result envelope for tools/call.
type toolCallResult struct {
	Content []contentItem `json:"content"`
	IsError bool          `json:"isError"`
}

// MissionTelemetry describes the outcome of the last tool mission.
type MissionTelemetry struct {
	Tool            string    `json:"tool"`
	Intent          string    `json:"intent,omitempty"`
	Status          string    `json:"status"`
	Mode            string    `json:"mode"`
	Label           string    `json:"label,omitempty"`
	X               int       `json:"x,omitempty"`
	Y               int       `json:"y,omitempty"`
	Grid            string    `json:"grid,omitempty"`
	ScreenW         int       `json:"screen_w,omitempty"`
	ScreenH         int       `json:"screen_h,omitempty"`
	DurationMs      int64     `json:"duration_ms"`
	OllamaConnected bool      `json:"ollama_connected"`
	CompletedAt     time.Time `json:"completed_at"`
}

// Server is the GhostOperator MCP stdio server.
type Server struct {
	Version string
	Machine machine.Machine
	Config  *config.AppConfig
	// Vision is the Ollama vision client. It may be nil (invalid endpoint or
	// offline mode); in that case tools run in Simulation/Fallback mode.
	Vision *llm.VisionClient

	mu        sync.Mutex
	telemetry *MissionTelemetry
}

// NewServer creates an MCP server wired to the existing GhostOperator engines.
// vision may be nil to force Simulation/Fallback diagnostics.
func NewServer(version string, cfg *config.AppConfig, m machine.Machine, visionClient *llm.VisionClient) *Server {
	return &Server{
		Version: version,
		Machine: m,
		Config:  cfg,
		Vision:  visionClient,
	}
}

// Serve runs the JSON-RPC 2.0 loop until the input reaches EOF.
//
// Framing is newline-delimited JSON (the MCP stdio transport): each line
// holds one request and each response is encoded as a single line on out.
// Reading line-by-line guarantees progress even on malformed input, so a
// bad message can never wedge the loop. Human-readable logs go to logW.
func (s *Server) Serve(in io.Reader, out io.Writer, logW io.Writer) error {
	reader := bufio.NewReader(in)
	enc := json.NewEncoder(out)

	for {
		line, rerr := reader.ReadString('\n')
		trimmed := strings.TrimSpace(line)

		if trimmed != "" {
			var req rpcRequest
			if uerr := json.Unmarshal([]byte(trimmed), &req); uerr != nil {
				// Malformed JSON: answer with a parse error (id null).
				if werr := enc.Encode(rpcResponse{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &rpcError{Code: codeParseError, Message: "parse error: " + uerr.Error()}}); werr != nil {
					return werr
				}
			} else {
				resp := s.handle(&req, logW)
				if resp != nil {
					if werr := enc.Encode(resp); werr != nil {
						return werr
					}
				}
			}
		}

		if rerr != nil {
			if errors.Is(rerr, io.EOF) {
				return nil
			}
			return rerr
		}
	}
}

// isNotification reports whether the request carries no id (JSON-RPC 2.0
// notifications must never produce a response).
func isNotification(req *rpcRequest) bool {
	return len(req.ID) == 0 || string(req.ID) == "null"
}

// handle dispatches a single decoded request and returns the response, or nil
// for notifications.
func (s *Server) handle(req *rpcRequest, logW io.Writer) *rpcResponse {
	if req.JSONRPC != "" && req.JSONRPC != "2.0" {
		if isNotification(req) {
			return nil
		}
		return s.errorResponse(req.ID, codeInvalidParams, fmt.Sprintf("unsupported jsonrpc version %q", req.JSONRPC))
	}

	switch req.Method {
	case "initialize":
		if isNotification(req) {
			return nil
		}
		return s.handleInitialize(req.ID)
	case "notifications/initialized", "initialized":
		// Client-side notification after handshake: nothing to answer.
		return nil
	case "ping":
		if isNotification(req) {
			return nil
		}
		return s.okResponse(req.ID, map[string]interface{}{})
	case "tools/list":
		if isNotification(req) {
			return nil
		}
		return s.handleToolsList(req.ID)
	case "tools/call":
		if isNotification(req) {
			return nil
		}
		return s.handleToolsCall(req, logW)
	default:
		if isNotification(req) {
			return nil
		}
		return s.errorResponse(req.ID, codeMethodNotFound, fmt.Sprintf("method %q not found", req.Method))
	}
}

func (s *Server) okResponse(id json.RawMessage, result interface{}) *rpcResponse {
	raw, err := json.Marshal(result)
	if err != nil {
		return s.errorResponse(id, codeInternalError, "result marshal failed: "+err.Error())
	}
	return &rpcResponse{JSONRPC: "2.0", ID: id, Result: raw}
}

func (s *Server) errorResponse(id json.RawMessage, code int, msg string) *rpcResponse {
	return &rpcResponse{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: code, Message: msg}}
}

// handleInitialize answers the MCP handshake.
func (s *Server) handleInitialize(id json.RawMessage) *rpcResponse {
	return s.okResponse(id, map[string]interface{}{
		"protocolVersion": ProtocolVersion,
		"capabilities": map[string]interface{}{
			"tools": map[string]interface{}{"listChanged": false},
		},
		"serverInfo": map[string]interface{}{
			"name":    "ghostoperator",
			"version": s.Version,
		},
	})
}

// toolDefinition describes an exposed MCP tool.
type toolDefinition struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	InputSchema map[string]interface{} `json:"inputSchema"`
}

// toolDefinitions returns the catalog wired to the PhantomPulse vision
// pipeline and the Ghost Glide organic movement engine.
func toolDefinitions() []toolDefinition {
	return []toolDefinition{
		{
			Name: ToolVisualInspectAndAct,
			Description: "Captures the screen, applies the alphanumeric Grid Vision overlay (A1..Z50), queries the local VLM " +
				"(moondream via Ollama) to locate the requested element and executes organic CORDIC Bezier mouse/keyboard " +
				"actions (Ghost Glide engine) at the detected target. When Ollama is unreachable it returns grid " +
				"diagnostics in Simulation/Fallback mode without executing any action.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"intent": map[string]interface{}{
						"type":        "string",
						"description": "What to locate and act on (e.g. 'the search box')",
					},
					"grid_density": map[string]interface{}{
						"type":        "string",
						"description": "Optional Grid Vision density override, e.g. '12x12' or '20x20' (max 50x50)",
					},
					"dry_run": map[string]interface{}{
						"type":        "boolean",
						"description": "If true, report the detected target without moving or clicking",
					},
				},
				"required": []string{"intent"},
			},
		},
		{
			Name: ToolGetVisualStatus,
			Description: "Returns the GhostOperator hardware profile, screen resolution, active Grid Vision density, " +
				"Ollama connectivity and the last mission telemetry.",
			InputSchema: map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			},
		},
	}
}

func (s *Server) handleToolsList(id json.RawMessage) *rpcResponse {
	return s.okResponse(id, map[string]interface{}{"tools": toolDefinitions()})
}

func (s *Server) handleToolsCall(req *rpcRequest, logW io.Writer) *rpcResponse {
	var params toolCallParams
	if err := json.Unmarshal(req.Params, &params); err != nil || params.Name == "" {
		return s.errorResponse(req.ID, codeInvalidParams, "invalid tools/call params: name is required")
	}

	args := params.Arguments
	if args == nil {
		args = map[string]interface{}{}
	}

	ctx, cancel := context.WithTimeout(context.Background(), toolCallTimeout)
	defer cancel()

	var (
		result toolCallResult
	)
	switch params.Name {
	case ToolVisualInspectAndAct:
		result = s.toolVisualInspectAndAct(ctx, args)
	case ToolGetVisualStatus:
		result = s.toolGetVisualStatus(ctx)
	default:
		return s.errorResponse(req.ID, codeInvalidParams, fmt.Sprintf("unknown tool %q", params.Name))
	}

	if logW != nil {
		fmt.Fprintf(logW, "[MCP] tools/call %s -> %s (%d content bytes)\n", params.Name, resultContentStatus(result), len(result.Content))
	}

	return s.okResponse(req.ID, result)
}

// resultContentStatus extracts a short status tag for logging.
func resultContentStatus(r toolCallResult) string {
	if r.IsError {
		return "error"
	}
	return "ok"
}

// setTelemetry stores the last mission telemetry (thread-safe).
func (s *Server) setTelemetry(t *MissionTelemetry) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.telemetry = t
}

// getTelemetry returns a copy of the last mission telemetry, or nil.
func (s *Server) getTelemetry() *MissionTelemetry {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.telemetry == nil {
		return nil
	}
	cp := *s.telemetry
	return &cp
}

// ollamaConnected probes the configured Ollama endpoint with a short timeout.
func (s *Server) ollamaConnected(ctx context.Context) bool {
	if s.Vision == nil {
		return false
	}
	pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return s.Vision.Ping(pingCtx) == nil
}

// textResult builds a successful MCP result carrying one text content block.
func textResult(text string) toolCallResult {
	return toolCallResult{Content: []contentItem{{Type: "text", Text: text}}, IsError: false}
}

// errorResult builds a failed MCP result carrying one text content block.
func errorResult(text string) toolCallResult {
	return toolCallResult{Content: []contentItem{{Type: "text", Text: text}}, IsError: true}
}

// resolveGrid computes the active grid density honouring the optional tool
// override and the weak-hardware cap used by PhantomPulse.
func (s *Server) resolveGrid(args map[string]interface{}) (int, int) {
	rows, cols := core.ParseGridDensity(s.Config.GridDensity)
	if raw, ok := args["grid_density"].(string); ok && raw != "" {
		rows, cols = core.ParseGridDensity(raw)
	}
	if core.DetectHardwareProfile().IsWeak && rows > 12 {
		rows, cols = 12, 12
	}
	return rows, cols
}

// argString extracts a string argument.
func argString(args map[string]interface{}, key string) string {
	v, _ := args[key].(string)
	return v
}

// argBool extracts a boolean argument.
func argBool(args map[string]interface{}, key string) bool {
	v, _ := args[key].(bool)
	return v
}

// toolVisualInspectAndAct implements the visual_inspect_and_act MCP tool:
// capture -> Grid Vision overlay -> local VLM (or fallback diagnostics) ->
// organic CORDIC Bezier mouse/keyboard action via the machine interface.
func (s *Server) toolVisualInspectAndAct(ctx context.Context, args map[string]interface{}) toolCallResult {
	start := time.Now()
	intent := argString(args, "intent")
	if intent == "" {
		intent = "the most salient interactive element on the screen"
	}

	ollamaOK := s.ollamaConnected(ctx)

	img, err := s.Machine.Capture()
	if err != nil {
		s.setTelemetry(&MissionTelemetry{
			Tool: ToolVisualInspectAndAct, Intent: intent, Status: "error",
			Mode: s.modeName(ollamaOK), DurationMs: time.Since(start).Milliseconds(),
			OllamaConnected: ollamaOK, CompletedAt: time.Now(),
		})
		return errorResult(fmt.Sprintf("capture failed: %v", err))
	}
	bounds := img.Bounds()

	rows, cols := s.resolveGrid(args)
	gridData, err := vision.DrawGrid(img, vision.GridConfig{Rows: rows, Cols: cols})
	if err != nil {
		s.setTelemetry(&MissionTelemetry{
			Tool: ToolVisualInspectAndAct, Intent: intent, Status: "error",
			Mode: s.modeName(ollamaOK), DurationMs: time.Since(start).Milliseconds(),
			OllamaConnected: ollamaOK, CompletedAt: time.Now(),
		})
		return errorResult(fmt.Sprintf("grid generation failed: %v", err))
	}
	_ = vision.SaveDebugFrame(gridData)

	if !ollamaOK {
		// Simulation/Fallback mode: report grid diagnostics, never act.
		payload := map[string]interface{}{
			"mode":             "simulation",
			"ollama_connected": false,
			"intent":           intent,
			"screen":           fmt.Sprintf("%dx%d", bounds.Dx(), bounds.Dy()),
			"grid":             fmt.Sprintf("%dx%d", rows, cols),
			"cells":            rows * cols,
			"note":             "Ollama unreachable: returning grid diagnostics only. No mouse/keyboard action was executed. Install Ollama (https://ollama.com/download) and run 'ollama pull moondream' to enable full AI vision.",
		}
		raw, _ := json.Marshal(payload)
		s.setTelemetry(&MissionTelemetry{
			Tool: ToolVisualInspectAndAct, Intent: intent, Status: "simulation", Mode: "simulation",
			Grid: fmt.Sprintf("%dx%d", rows, cols), ScreenW: bounds.Dx(), ScreenH: bounds.Dy(),
			DurationMs: time.Since(start).Milliseconds(), OllamaConnected: false, CompletedAt: time.Now(),
		})
		return textResult(string(raw))
	}

	label, err := s.Vision.ReasonFast(ctx, gridData, intent)
	if err != nil {
		s.setTelemetry(&MissionTelemetry{
			Tool: ToolVisualInspectAndAct, Intent: intent, Status: "error",
			Mode: "ai", Grid: fmt.Sprintf("%dx%d", rows, cols),
			ScreenW: bounds.Dx(), ScreenH: bounds.Dy(),
			DurationMs: time.Since(start).Milliseconds(), OllamaConnected: true, CompletedAt: time.Now(),
		})
		return errorResult(fmt.Sprintf("vision reasoning failed: %v", err))
	}

	x, y, err := vision.MapLabelToPixel(label, bounds, vision.GridConfig{Rows: rows, Cols: cols})
	if err != nil {
		s.setTelemetry(&MissionTelemetry{
			Tool: ToolVisualInspectAndAct, Intent: intent, Status: "error", Mode: "ai",
			Label: label, Grid: fmt.Sprintf("%dx%d", rows, cols),
			ScreenW: bounds.Dx(), ScreenH: bounds.Dy(),
			DurationMs: time.Since(start).Milliseconds(), OllamaConnected: true, CompletedAt: time.Now(),
		})
		return errorResult(fmt.Sprintf("mapping label to pixel failed: %v", err))
	}

	actions := []string{}
	if argBool(args, "dry_run") {
		payload := map[string]interface{}{
			"mode": "ai", "dry_run": true, "intent": intent, "label": label,
			"x": x, "y": y, "grid": fmt.Sprintf("%dx%d", rows, cols),
			"screen": fmt.Sprintf("%dx%d", bounds.Dx(), bounds.Dy()),
			"note":   "dry_run: target located, no movement executed",
		}
		raw, _ := json.Marshal(payload)
		s.setTelemetry(&MissionTelemetry{
			Tool: ToolVisualInspectAndAct, Intent: intent, Status: "dry_run", Mode: "ai",
			Label: label, X: x, Y: y, Grid: fmt.Sprintf("%dx%d", rows, cols),
			ScreenW: bounds.Dx(), ScreenH: bounds.Dy(),
			DurationMs: time.Since(start).Milliseconds(), OllamaConnected: true, CompletedAt: time.Now(),
		})
		return textResult(string(raw))
	}

	// Organic approach: Ghost Glide movement (CORDIC Bezier underneath) then click.
	if err := s.Machine.Move(x, y); err != nil {
		return errorResult(fmt.Sprintf("move failed: %v", err))
	}
	actions = append(actions, "move")
	if err := s.Machine.Click(x, y); err != nil {
		return errorResult(fmt.Sprintf("click failed: %v", err))
	}
	actions = append(actions, "click")

	payload := map[string]interface{}{
		"mode": "ai", "intent": intent, "label": label, "x": x, "y": y,
		"grid":        fmt.Sprintf("%dx%d", rows, cols),
		"screen":      fmt.Sprintf("%dx%d", bounds.Dx(), bounds.Dy()),
		"actions":     actions,
		"duration_ms": time.Since(start).Milliseconds(),
	}
	raw, _ := json.Marshal(payload)
	s.setTelemetry(&MissionTelemetry{
		Tool: ToolVisualInspectAndAct, Intent: intent, Status: "success", Mode: "ai",
		Label: label, X: x, Y: y, Grid: fmt.Sprintf("%dx%d", rows, cols),
		ScreenW: bounds.Dx(), ScreenH: bounds.Dy(),
		DurationMs: time.Since(start).Milliseconds(), OllamaConnected: true, CompletedAt: time.Now(),
	})
	return textResult(string(raw))
}

// toolGetVisualStatus implements the get_visual_status MCP tool.
func (s *Server) toolGetVisualStatus(ctx context.Context) toolCallResult {
	profile := core.DetectHardwareProfile()
	ollamaOK := s.ollamaConnected(ctx)

	screenW, screenH := 0, 0
	if img, err := s.Machine.Capture(); err == nil {
		b := img.Bounds()
		screenW, screenH = b.Dx(), b.Dy()
	}

	status := map[string]interface{}{
		"version":          s.Version,
		"mode":             s.modeName(ollamaOK),
		"ollama_connected": ollamaOK,
		"ollama_model":     s.Config.OllamaModel,
		"ollama_endpoint":  s.Config.OllamaEndpoint,
		"grid_density":     s.Config.GridDensity,
		"screen": map[string]interface{}{
			"width":  screenW,
			"height": screenH,
		},
		"hardware": map[string]interface{}{
			"total_ram_bytes": profile.TotalRAMBytes,
			"free_ram_bytes":  profile.FreeRAMBytes,
			"num_cpu":         profile.NumCPU,
			"is_weak":         profile.IsWeak,
			"reason":          profile.Reason,
		},
	}
	if t := s.getTelemetry(); t != nil {
		status["last_mission"] = t
	}
	raw, err := json.Marshal(status)
	if err != nil {
		return errorResult("status marshal failed: " + err.Error())
	}
	return textResult(string(raw))
}

// modeName maps connectivity to the operational mode label.
func (s *Server) modeName(ollamaOK bool) string {
	if ollamaOK {
		return "ai"
	}
	return "simulation"
}
