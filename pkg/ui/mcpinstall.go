package ui

// 1-Click MCP auto-installer: detects the Claude Desktop / Cursor MCP
// configuration files on the user's machine, safely backs them up and
// injects the "ghostoperator" server entry. Pure stdlib, zero CGO.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// mcpCandidate is one detectable MCP config file.
type mcpCandidate struct {
	App  string `json:"app"` // "claude" | "cursor"
	Path string `json:"path"`
}

// detectMCPCandidates returns every known MCP config path and whether the
// file already exists on this machine.
func detectMCPCandidates() []mcpCandidate {
	candidates := []mcpCandidate{}
	if dir, err := os.UserConfigDir(); err == nil {
		candidates = append(candidates, mcpCandidate{
			App:  "claude",
			Path: filepath.Join(dir, "Claude", "claude_desktop_config.json"),
		})
	}
	if home, err := os.UserHomeDir(); err == nil {
		candidates = append(candidates, mcpCandidate{
			App:  "cursor",
			Path: filepath.Join(home, ".cursor", "mcp.json"),
		})
	}
	return candidates
}

// injectMCPEntry merges the ghostoperator MCP server entry into configPath,
// preserving every existing key. When the file exists it is first backed up
// as <name>.ghost-backup-<unix-ts>. The file is written with 0600 and its
// directory created with 0700.
func injectMCPEntry(configPath, exePath string) (action string, backup string, err error) {
	data := []byte("{}")
	if raw, err := os.ReadFile(configPath); err == nil {
		data = raw
		// Back up the user's file before touching it.
		backup = configPath + ".ghost-backup-" + fmt.Sprint(time.Now().Unix())
		if err := os.WriteFile(backup, raw, 0600); err != nil {
			return "", "", fmt.Errorf("cannot back up %s: %w", configPath, err)
		}
	} else if !os.IsNotExist(err) {
		return "", "", fmt.Errorf("cannot read %s: %w", configPath, err)
	}

	var cfg map[string]interface{}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return "", "", fmt.Errorf("%s is not valid JSON: %w", configPath, err)
	}
	if cfg == nil {
		cfg = map[string]interface{}{}
	}
	servers, _ := cfg["mcpServers"].(map[string]interface{})
	if servers == nil {
		servers = map[string]interface{}{}
	}
	servers["ghostoperator"] = map[string]interface{}{
		"command": exePath,
		"args":    []string{"--mcp"},
	}
	cfg["mcpServers"] = servers

	out, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return "", "", err
	}
	if dir := filepath.Dir(configPath); dir != "" {
		if err := os.MkdirAll(dir, 0700); err != nil {
			return "", "", fmt.Errorf("cannot create config directory: %w", err)
		}
	}
	if err := os.WriteFile(configPath, out, 0600); err != nil {
		return "", "", fmt.Errorf("cannot write %s: %w", configPath, err)
	}
	if backup != "" {
		return "updated", backup, nil
	}
	return "created", "", nil
}

// registerMCPEndpoints wires POST /api/mcp/install (CSRF protected).
func registerMCPEndpoints(mux *http.ServeMux) {
	mux.HandleFunc("/api/mcp/install", csrfMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", 405)
			return
		}

		exePath, err := os.Executable()
		if err != nil {
			exePath = "ghost" // fall back to PATH lookup
		}

		candidates := detectMCPCandidates()
		targets := []map[string]interface{}{}
		installedAny := false
		existing := 0
		for _, c := range candidates {
			_, statErr := os.Stat(c.Path)
			if statErr != nil {
				continue // app not installed on this machine
			}
			existing++
			action, backup, err := injectMCPEntry(c.Path, exePath)
			if err != nil {
				targets = append(targets, map[string]interface{}{"app": c.App, "path": c.Path, "action": "error", "error": err.Error()})
				continue
			}
			installedAny = true
			targets = append(targets, map[string]interface{}{"app": c.App, "path": c.Path, "action": action, "backup": backup})
		}

		// Nothing detected yet: create the Cursor global config so the user
		// still gets a working one-click setup (Cursor reads it on launch).
		status := "installed"
		hint := "Restart Claude / Cursor to use your new eyes."
		if existing == 0 {
			var cursorPath string
			for _, c := range candidates {
				if c.App == "cursor" {
					cursorPath = c.Path
				}
			}
			if cursorPath == "" {
				status = "not_found"
				hint = "No Claude Desktop or Cursor installation detected. Add the MCP entry manually: claude mcp add ghostoperator ghost.exe --mcp"
			} else {
				action, _, err := injectMCPEntry(cursorPath, exePath)
				if err != nil {
					status = "error"
					hint = err.Error()
					targets = append(targets, map[string]interface{}{"app": "cursor", "path": cursorPath, "action": "error", "error": err.Error()})
				} else {
					installedAny = true
					hint = "Created a fresh Cursor MCP config. Restart Cursor to use your new eyes."
					targets = append(targets, map[string]interface{}{"app": "cursor", "path": cursorPath, "action": action})
				}
			}
		}
		if installedAny && status != "not_found" && status != "error" {
			status = "installed"
		}

		writeJSON(w, map[string]interface{}{
			"status":  status,
			"targets": targets,
			"hint":    hint,
			"command": "claude mcp add ghostoperator ghost.exe --mcp",
		})
	}))
}
