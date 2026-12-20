package core

import (
	"context"
	"image"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/TheAngelNerozzi/ghostoperator/internal/machine"
	"github.com/TheAngelNerozzi/ghostoperator/pkg/config"
)

// engineStubMachine satisfies machine.Machine for the Zero-AI engine tests.
type engineStubMachine struct {
	mu           sync.Mutex
	screen       image.Image
	interrupted  bool
	moves        int
	clicks       int
	doubleClicks int
	typed        []string
}

func (s *engineStubMachine) Capture() (image.Image, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.screen == nil {
		return nil, image.ErrFormat
	}
	return s.screen, nil
}
func (s *engineStubMachine) Move(x, y int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.moves++
	return nil
}
func (s *engineStubMachine) Click(x, y int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.clicks++
	return nil
}
func (s *engineStubMachine) DoubleClick(x, y int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.doubleClicks++
	return nil
}
func (s *engineStubMachine) Type(text string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.typed = append(s.typed, text)
	return nil
}
func (s *engineStubMachine) IsInterrupted() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.interrupted
}
func (s *engineStubMachine) ResetIntervention() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.interrupted = false
}

func engineConfig() *config.AppConfig {
	return &config.AppConfig{
		OllamaEndpoint: "http://127.0.0.1:1",
		OllamaModel:    "moondream",
		GridDensity:    "20x20",
	}
}

func TestResolveSpeedProfile(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"", ProfileNormal},
		{ProfileFast, ProfileFast},
		{ProfileNormal, ProfileNormal},
		{ProfileStealth, ProfileStealth},
	}
	for _, tc := range cases {
		mover, name, err := resolveSpeedProfile(tc.in)
		if err != nil {
			t.Fatalf("profile %q: unexpected error %v", tc.in, err)
		}
		if name != tc.want {
			t.Fatalf("profile %q resolved to %q, want %q", tc.in, name, tc.want)
		}
		if mover.Steps <= 0 || mover.StepDelayMs <= 0 {
			t.Fatalf("profile %q produced invalid mover: steps=%d delay=%dms", tc.in, mover.Steps, mover.StepDelayMs)
		}
	}
	if _, _, err := resolveSpeedProfile("warp"); err == nil {
		t.Fatal("unknown profile must be rejected")
	}
}

func TestRunDeterministicActProfiles(t *testing.T) {
	cfg := engineConfig()
	for _, profile := range []string{ProfileFast, ProfileNormal, ProfileStealth} {
		m := &engineStubMachine{screen: image.NewRGBA(image.Rect(0, 0, 1920, 1080))}
		res, err := RunDeterministicAct(cfg, m, ActRequest{X: 800, Y: 600, Action: "click", Profile: profile}, 100, 100)
		if err != nil {
			t.Fatalf("%s: unexpected error %v", profile, err)
		}
		if res.Status != "success" {
			t.Fatalf("%s: status = %q, want success", profile, res.Status)
		}
		if res.Profile != profile {
			t.Fatalf("%s: echoed profile = %q", profile, res.Profile)
		}
		if res.Steps < 8 || res.Steps > 30 {
			t.Fatalf("%s: CORDIC waypoints = %d, want 8..30", profile, res.Steps)
		}
		if m.clicks != 1 {
			t.Fatalf("%s: clicks = %d, want 1", profile, m.clicks)
		}
	}
}

func TestRunDeterministicActEmergencyStop(t *testing.T) {
	cfg := engineConfig()
	m := &engineStubMachine{interrupted: true} // emergency stop mid-glide
	res, err := RunDeterministicAct(cfg, m, ActRequest{X: 800, Y: 600, Action: "click", Profile: ProfileStealth}, 0, 0)
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if res.Status != "interrupted" {
		t.Fatalf("status = %q, want interrupted", res.Status)
	}
	if m.clicks != 0 {
		t.Fatalf("clicks = %d, want 0 (no action may execute after emergency stop)", m.clicks)
	}
	if !strings.Contains(res.Message, "emergency stop") {
		t.Fatalf("message missing emergency stop note: %q", res.Message)
	}
}

func TestRunDeterministicActValidatesInput(t *testing.T) {
	cfg := engineConfig()
	m := &engineStubMachine{}
	cases := []ActRequest{
		{Action: "click"},                              // no target
		{X: -1, Y: 0, Action: "click"},                 // negative coords
		{X: 1, Y: 1, Action: "format_disk"},            // unknown action
		{X: 1, Y: 1, Action: "type"},                   // type without text
		{Cell: "ZZ999999", Action: "click"},            // invalid cell
		{X: 1, Y: 1, Action: "click", Profile: "warp"}, // unknown profile
	}
	for i, req := range cases {
		if _, err := RunDeterministicAct(cfg, m, req, 0, 0); err == nil {
			t.Fatalf("case %d (%+v): expected validation error, got nil", i, req)
		}
	}
	if m.clicks+m.doubleClicks+len(m.typed) != 0 {
		t.Fatal("no action may execute for invalid requests")
	}
}

func TestParseWorkflow(t *testing.T) {
	yaml := `
# deterministic Ghost Glide workflow (no Ollama needed)
- cell: J14
  action: click
  profile: stealth
- xy: "960, 540"
  action: double_click
- action: type
  text: ghost operator online
  profile: fast
`
	steps, err := ParseWorkflow([]byte(yaml))
	if err != nil {
		t.Fatalf("ParseWorkflow failed: %v", err)
	}
	if len(steps) != 3 {
		t.Fatalf("steps = %d, want 3", len(steps))
	}
	if steps[0].Cell != "J14" || steps[0].Action != "click" || steps[0].Profile != ProfileStealth {
		t.Fatalf("step 0 wrong: %+v", steps[0])
	}
	if steps[1].XY != "960, 540" || steps[1].Action != "double_click" {
		t.Fatalf("step 1 wrong: %+v", steps[1])
	}
	if steps[2].Action != "type" || steps[2].Text != "ghost operator online" || steps[2].Profile != ProfileFast {
		t.Fatalf("step 2 wrong: %+v", steps[2])
	}

	if _, err := ParseWorkflow([]byte("not: a: workflow: list")); err == nil {
		t.Fatal("non-list YAML must be rejected")
	}
	if _, err := ParseWorkflow([]byte("# only comments")); err == nil {
		t.Fatal("empty workflow must be rejected")
	}
}

func TestRunWorkflowEndToEnd(t *testing.T) {
	cfg := engineConfig()
	m := &engineStubMachine{screen: image.NewRGBA(image.Rect(0, 0, 1920, 1080))}

	workflow := `
- cell: J14
  action: click
  profile: fast
- xy: "500, 300"
  action: type
  text: mission online
`
	// ParseWorkflow + RunWorkflow read from disk: write a temp file.
	dir := t.TempDir()
	file := dir + "/workflow.yaml"
	if err := writeTestFile(file, workflow); err != nil {
		t.Fatalf("cannot write workflow file: %v", err)
	}

	logs := []string{}
	summary, err := RunWorkflow(context.Background(), cfg, m, file, func(s string) { logs = append(logs, s) })
	if err != nil {
		t.Fatalf("RunWorkflow failed: %v", err)
	}
	if summary.Total != 2 || summary.OK != 2 || summary.Failed != 0 {
		t.Fatalf("summary = %+v, want 2/2 ok", summary)
	}
	if len(summary.Results) != 2 {
		t.Fatalf("results = %d, want 2", len(summary.Results))
	}
	if m.clicks != 1 || len(m.typed) != 1 || m.typed[0] != "mission online" {
		t.Fatalf("machine state wrong: clicks=%d typed=%v", m.clicks, m.typed)
	}
	if len(logs) < 2 {
		t.Fatalf("workflow logs missing: %v", logs)
	}
}

func TestRunWorkflowRejectsBadFile(t *testing.T) {
	cfg := engineConfig()
	m := &engineStubMachine{}
	if _, err := RunWorkflow(context.Background(), cfg, m, "/nonexistent/workflow.yaml", nil); err == nil {
		t.Fatal("missing workflow file must be rejected")
	}
}

// writeTestFile writes the temp workflow YAML with restrictive permissions.
func writeTestFile(path, content string) error {
	return os.WriteFile(path, []byte(content), 0o600)
}

// interface guard: engineStubMachine must satisfy the Machine contract.
var _ machine.Machine = (*engineStubMachine)(nil)
