package record

import (
	"context"
	"image"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/TheAngelNerozzi/ghostoperator/internal/machine"
	"github.com/TheAngelNerozzi/ghostoperator/pkg/config"
)

// fakePoller scripts cursor/button/escape state for deterministic tests.
type fakePoller struct {
	mu     sync.Mutex
	x, y   int
	posOK  bool
	down   bool
	escape bool
}

func (f *fakePoller) Position() (int, int, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.x, f.y, f.posOK
}
func (f *fakePoller) PrimaryDown() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.down
}
func (f *fakePoller) EscapePressed() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.escape
}

func (f *fakePoller) click(x, y int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.x, f.y, f.posOK, f.down = x, y, true, true
}

func (f *fakePoller) release() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.down = false
}

func (f *fakePoller) pressEscape() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.escape = true
}

// recMachine satisfies machine.Machine and counts clicks for replay tests.
type recMachine struct {
	mu           sync.Mutex
	clicks       int
	lastX, lastY int
}

func (m *recMachine) Capture() (image.Image, error) {
	return image.NewRGBA(image.Rect(0, 0, 1920, 1080)), nil
}
func (m *recMachine) Move(x, y int) error { return nil }
func (m *recMachine) Click(x, y int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.clicks++
	m.lastX, m.lastY = x, y
	return nil
}
func (m *recMachine) DoubleClick(x, y int) error { return nil }
func (m *recMachine) Type(text string) error     { return nil }
func (m *recMachine) IsInterrupted() bool        { return false }
func (m *recMachine) ResetIntervention()         {}

var _ machine.Machine = (*recMachine)(nil)

func TestRecorderCapturesClickEdges(t *testing.T) {
	p := &fakePoller{}
	r := NewRecorder(p)
	r.interval = 5 * time.Millisecond // fast polling for the test

	if err := r.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	// Click at (100, 200), then at (300, 400).
	p.click(100, 200)
	time.Sleep(30 * time.Millisecond)
	p.release()
	time.Sleep(30 * time.Millisecond)
	p.click(300, 400)
	time.Sleep(30 * time.Millisecond)
	p.release()
	time.Sleep(30 * time.Millisecond)

	mission, err := r.Stop()
	if err != nil {
		t.Fatalf("Stop failed: %v", err)
	}
	if mission == nil {
		t.Fatal("mission is nil")
	}
	if len(mission.Steps) != 2 {
		t.Fatalf("steps = %d, want 2 (%+v)", len(mission.Steps), mission.Steps)
	}
	if mission.Steps[0].X != 100 || mission.Steps[0].Y != 200 {
		t.Fatalf("step 0 = (%d,%d), want (100,200)", mission.Steps[0].X, mission.Steps[0].Y)
	}
	if mission.Steps[1].X != 300 || mission.Steps[1].Y != 400 {
		t.Fatalf("step 1 = (%d,%d), want (300,400)", mission.Steps[1].X, mission.Steps[1].Y)
	}
	if mission.DurationMs <= 0 {
		t.Fatalf("duration not recorded: %d", mission.DurationMs)
	}
}

func TestRecorderEscapeStopsSession(t *testing.T) {
	p := &fakePoller{}
	r := NewRecorder(p)
	r.interval = 5 * time.Millisecond

	if err := r.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	p.click(50, 60)
	time.Sleep(30 * time.Millisecond)
	p.release()
	p.pressEscape() // the loop must self-stop on ESC

	// Wait for the loop to finish on its own.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if _, elapsed, _ := r.Status(); elapsed == 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	mission, err := r.Stop() // idempotent after ESC self-stop
	if err != nil {
		t.Fatalf("Stop after ESC failed: %v", err)
	}
	if mission == nil || len(mission.Steps) != 1 {
		t.Fatalf("mission after ESC = %+v, want 1 step", mission)
	}
}

func TestRecorderDoubleStartAndEmptyStop(t *testing.T) {
	p := &fakePoller{}
	r := NewRecorder(p)
	r.interval = 5 * time.Millisecond

	if err := r.Start(); err != nil {
		t.Fatalf("first Start failed: %v", err)
	}
	if err := r.Start(); err == nil {
		t.Fatal("double Start must fail")
	}
	// Stop with zero clicks: valid empty mission (headless-friendly).
	mission, err := r.Stop()
	if err != nil {
		t.Fatalf("Stop failed: %v", err)
	}
	if len(mission.Steps) != 0 {
		t.Fatalf("expected empty mission, got %+v", mission.Steps)
	}
	if _, err := r.Stop(); err != nil {
		t.Fatalf("second Stop must stay idempotent, got %v", err)
	}

	// A fresh recorder with no session at all must error.
	if _, err := NewRecorder(p).Stop(); err == nil {
		t.Fatal("Stop without Start must error")
	}
}

func TestSanitizeName(t *testing.T) {
	cases := map[string]string{
		"My Cool Mission!": "My Cool Mission",
		"../../etc/passwd": "etcpasswd",
		"  ":               "", // empty -> auto name applied on save
	}
	for in, want := range cases {
		if got := SanitizeName(in); got != want && want != "" {
			t.Fatalf("SanitizeName(%q) = %q, want %q", in, got, want)
		}
	}
	if SanitizeName("") == "" {
		t.Fatal("empty name must get an auto-generated name")
	}
}

func TestMissionStorageRoundTrip(t *testing.T) {
	dir := t.TempDir()

	mission := &Mission{
		Name:       "Open Browser",
		CreatedAt:  time.Now(),
		DurationMs: 1500,
		Steps:      []Step{{X: 10, Y: 20, DelayMs: 100}, {X: 30, Y: 40, DelayMs: 200}},
	}
	if err := SaveMission(dir, mission); err != nil {
		t.Fatalf("SaveMission failed: %v", err)
	}

	// 0600 permissions on the mission file.
	info, err := os.Stat(filepath.Join(dir, "Open Browser.json"))
	if err != nil {
		t.Fatalf("mission file missing: %v", err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("mission file perms = %v, want 0600", info.Mode().Perm())
	}

	list := ListMissions(dir)
	if len(list) != 1 || list[0].Name != "Open Browser" || list[0].Steps != 2 {
		t.Fatalf("ListMissions = %+v", list)
	}

	loaded, err := LoadMission(dir, "Open Browser")
	if err != nil {
		t.Fatalf("LoadMission failed: %v", err)
	}
	if len(loaded.Steps) != 2 || loaded.Steps[1].Y != 40 {
		t.Fatalf("loaded mission corrupted: %+v", loaded)
	}

	if err := DeleteMission(dir, "Open Browser"); err != nil {
		t.Fatalf("DeleteMission failed: %v", err)
	}
	if len(ListMissions(dir)) != 0 {
		t.Fatal("mission not deleted")
	}
	if err := DeleteMission(dir, "Ghost"); err == nil {
		t.Fatal("deleting a missing mission must error")
	}
}

func engineCfg() *config.AppConfig {
	return &config.AppConfig{OllamaEndpoint: "http://127.0.0.1:1", OllamaModel: "moondream", GridDensity: "20x20"}
}

func TestReplayMissionSpeeds(t *testing.T) {
	m := &recMachine{}
	cfg := engineCfg()

	mission := &Mission{
		Name: "Test",
		Steps: []Step{
			{X: 500, Y: 400, DelayMs: 0},
			{X: 700, Y: 600, DelayMs: 800},
		},
	}

	// Turbo: compressed pauses + fast glides.
	summary, err := ReplayMission(context.Background(), cfg, m, mission, SpeedTurbo, nil)
	if err != nil {
		t.Fatalf("ReplayMission turbo failed: %v", err)
	}
	if summary.OK != 2 || summary.Failed != 0 || summary.Total != 2 {
		t.Fatalf("turbo summary = %+v", summary)
	}
	if m.clicks != 2 {
		t.Fatalf("clicks = %d, want 2", m.clicks)
	}
	if m.lastX != 700 || m.lastY != 600 {
		t.Fatalf("final click = (%d,%d), want (700,600)", m.lastX, m.lastY)
	}

	// Chill: stealth glides; invalid speed must be rejected.
	if _, err := ReplayMission(context.Background(), cfg, m, mission, SpeedChill, nil); err != nil {
		t.Fatalf("ReplayMission chill failed: %v", err)
	}
	if _, err := ReplayMission(context.Background(), cfg, m, mission, "warp", nil); err == nil {
		t.Fatal("unknown replay speed must error")
	}
	empty := &Mission{Name: "Empty"}
	if _, err := ReplayMission(context.Background(), cfg, m, empty, SpeedNormal, nil); err == nil {
		t.Fatal("empty mission must error")
	}
}
