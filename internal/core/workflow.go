package core

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/TheAngelNerozzi/ghostoperator/internal/machine"
	"github.com/TheAngelNerozzi/ghostoperator/pkg/config"
	"gopkg.in/yaml.v3"
)

// WorkflowStep is one deterministic Zero-AI action inside a workflow file.
//
// The YAML subset accepted by `ghost run` maps 1:1 to ActRequest fields:
//
//	# workflow.yaml - deterministic Ghost Glide sequence (no Ollama needed)
//	- cell: J14
//	  action: click
//	  profile: stealth
//	- xy: "960, 540"
//	  action: double_click
//	- action: type
//	  text: ghost operator online
//	  profile: fast
type WorkflowStep struct {
	Cell    string `yaml:"cell"`
	XY      string `yaml:"xy"` // "X,Y" pixels, used when cell is empty
	Action  string `yaml:"action"`
	Text    string `yaml:"text"`
	Profile string `yaml:"profile"`
}

// WorkflowSummary aggregates the telemetry of a full `ghost run` execution.
type WorkflowSummary struct {
	File       string       `json:"file"`
	Total      int          `json:"total_steps"`
	OK         int          `json:"ok"`
	Failed     int          `json:"failed"`
	DurationMs int64        `json:"duration_ms"`
	Results    []*ActResult `json:"results"`
}

// ParseWorkflow decodes the deterministic workflow YAML subset.
func ParseWorkflow(data []byte) ([]WorkflowStep, error) {
	var steps []WorkflowStep
	if err := yaml.Unmarshal(data, &steps); err != nil {
		return nil, fmt.Errorf("invalid workflow file: %w", err)
	}
	if len(steps) == 0 {
		return nil, fmt.Errorf("workflow file contains no steps")
	}
	return steps, nil
}

// RunWorkflow executes every step of a --no-ai workflow through the
// deterministic CORDIC act engine, aborting on the first hard failure or
// user interruption. The cursor glides step-to-step: each step starts where
// the previous one ended (screen center for the very first step).
func RunWorkflow(ctx context.Context, cfg *config.AppConfig, m machine.Machine, file string, log func(string)) (*WorkflowSummary, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("cannot read workflow file: %w", err)
	}
	steps, err := ParseWorkflow(data)
	if err != nil {
		return nil, err
	}

	screenW, screenH := 0, 0
	if img, err := m.Capture(); err == nil {
		b := img.Bounds()
		screenW, screenH = b.Dx(), b.Dy()
	}
	curX, curY := screenW/2, screenH/2

	summary := &WorkflowSummary{File: file, Total: len(steps)}
	started := time.Now()

	for i, step := range steps {
		if err := ctx.Err(); err != nil {
			return summary, fmt.Errorf("workflow cancelled at step %d: %w", i+1, err)
		}
		req := ActRequest{
			Cell:    step.Cell,
			Action:  step.Action,
			Text:    step.Text,
			Profile: step.Profile,
		}
		if step.Cell == "" {
			x, y, err := ParseXY(step.XY)
			if err != nil {
				res := &ActResult{Status: "error", Action: step.Action, Profile: orNormal(step.Profile), Message: err.Error()}
				summary.Results = append(summary.Results, res)
				summary.Failed++
				return summary, fmt.Errorf("step %d: %w", i+1, err)
			}
			req.X, req.Y = x, y
		}

		if log != nil {
			log(fmt.Sprintf("[WORKFLOW] step %d/%d: %s %s (profile: %s)", i+1, len(steps), step.Action, targetName(step.Cell, step.XY), orNormal(step.Profile)))
		}

		res, err := RunDeterministicAct(cfg, m, req, curX, curY)
		if err != nil {
			res = &ActResult{Status: "error", Action: step.Action, Profile: orNormal(step.Profile), Message: err.Error()}
			summary.Results = append(summary.Results, res)
			summary.Failed++
			return summary, fmt.Errorf("step %d failed: %w", i+1, err)
		}
		summary.Results = append(summary.Results, res)
		if res.Status == "success" {
			summary.OK++
			curX, curY = res.X, res.Y
		} else {
			summary.Failed++
			return summary, fmt.Errorf("step %d aborted: %s (%s)", i+1, res.Status, res.Message)
		}
	}

	summary.DurationMs = time.Since(started).Milliseconds()
	return summary, nil
}

// ParseXY splits an "X,Y" coordinate pair (whitespace tolerated around the
// numbers). Exported so the CLI and the workflow runner share one parser.
func ParseXY(raw string) (int, int, error) {
	parts := strings.Split(raw, ",")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid xy %q (want \"X,Y\" pixels)", raw)
	}
	x, errX := strconv.Atoi(strings.TrimSpace(parts[0]))
	y, errY := strconv.Atoi(strings.TrimSpace(parts[1]))
	if errX != nil || errY != nil {
		return 0, 0, fmt.Errorf("invalid xy %q (want \"X,Y\" pixels)", raw)
	}
	if x < 0 || y < 0 {
		return 0, 0, fmt.Errorf("negative coordinates are not allowed")
	}
	return x, y, nil
}

// orNormal renders an empty profile as "normal" for display.
func orNormal(profile string) string {
	if profile == "" {
		return ProfileNormal
	}
	return profile
}

// targetName renders the step target for logs.
func targetName(cell, xy string) string {
	if cell != "" {
		return "@" + cell
	}
	if xy != "" {
		return "@(" + xy + ")"
	}
	return "@(center)"
}
