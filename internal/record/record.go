// Package record implements the "Magic Action Recorder": a polling-based
// recorder that turns raw mouse clicks into replayable Zero-AI missions.
//
// The recorder is fully cross-platform: on Windows it polls the cursor and
// primary button state via user32.dll (GetCursorPos / GetAsyncKeyState, pure
// syscalls — no CGO), while every other platform uses a graceful stub poller
// that reports no input, so tests and headless machines always pass.
package record

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/TheAngelNerozzi/ghostoperator/internal/core"
	"github.com/TheAngelNerozzi/ghostoperator/internal/machine"
	"github.com/TheAngelNerozzi/ghostoperator/pkg/config"
)

// Poller abstracts the raw cursor/button state. Implementations must be safe
// to call at high frequency from a single goroutine.
type Poller interface {
	// Position returns the current cursor coordinates (ok=false when the
	// platform cannot report it, e.g. headless CI).
	Position() (x, y int, ok bool)
	// PrimaryDown reports whether the primary mouse button is held down.
	PrimaryDown() bool
	// EscapePressed reports whether the ESC key is currently held down.
	EscapePressed() bool
}

// Step is one recorded click: where it happened and how long after the
// previous step (the natural pause the user made while recording).
type Step struct {
	X       int   `json:"x"`
	Y       int   `json:"y"`
	DelayMs int64 `json:"delay_ms"`
}

// Mission is a recorded click sequence saved under the user config directory.
type Mission struct {
	Name       string    `json:"name"`
	CreatedAt  time.Time `json:"created_at"`
	DurationMs int64     `json:"duration_ms"`
	Steps      []Step    `json:"steps"`
}

// Recorder turns primary-button click edges (up -> down transitions) into
// Mission steps. It never records movement alone: only real clicks, so
// replays stay deterministic and safe.
type Recorder struct {
	mu       sync.Mutex
	poller   Poller
	interval time.Duration

	running  bool
	stopCh   chan struct{}
	doneCh   chan struct{}
	started  time.Time
	lastStep time.Time
	mission  *Mission
}

// NewRecorder creates a recorder polling the given poller every ~80ms.
func NewRecorder(p Poller) *Recorder {
	return &Recorder{poller: p, interval: 80 * time.Millisecond}
}

// Start begins recording. It fails if a recording is already in progress.
func (r *Recorder) Start() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.running {
		return fmt.Errorf("a recording is already in progress")
	}
	r.running = true
	r.started = time.Now()
	r.lastStep = time.Now()
	r.mission = &Mission{Name: "", CreatedAt: time.Now(), Steps: []Step{}}
	r.stopCh = make(chan struct{})
	r.doneCh = make(chan struct{})
	go r.loop()
	return nil
}

// loop polls the poller until the stop channel closes or ESC is pressed.
func (r *Recorder) loop() {
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()
	defer close(r.doneCh)

	wasDown := false
	for {
		select {
		case <-r.stopCh:
			r.finish()
			return
		case <-ticker.C:
			if r.poller.EscapePressed() {
				r.finish()
				return
			}
			down := r.poller.PrimaryDown()
			if down && !wasDown {
				if x, y, ok := r.poller.Position(); ok {
					r.mu.Lock()
					if r.mission != nil {
						r.mission.Steps = append(r.mission.Steps, Step{
							X:       x,
							Y:       y,
							DelayMs: time.Since(r.lastStep).Milliseconds(),
						})
					}
					r.lastStep = time.Now()
					r.mu.Unlock()
				}
			}
			wasDown = down
		}
	}
}

// finish snapshots the recorded mission (called exactly once per session).
func (r *Recorder) finish() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.mission != nil {
		r.mission.DurationMs = time.Since(r.started).Milliseconds()
	}
	r.running = false
}

// Stop ends the recording and returns the captured mission. It is
// idempotent: if ESC already stopped the session the same mission is
// returned. A session with zero clicks still yields a valid (empty) mission
// so the UI can show a friendly "nothing captured" message.
func (r *Recorder) Stop() (*Mission, error) {
	r.mu.Lock()
	wasRunning := r.running
	stopCh, doneCh := r.stopCh, r.doneCh
	r.mu.Unlock()

	if !wasRunning && r.mission == nil {
		return nil, fmt.Errorf("no recording in progress")
	}
	if wasRunning {
		close(stopCh)
		select {
		case <-doneCh:
		case <-time.After(2 * time.Second):
			// The poll loop is stuck on a slow poller: proceed with what we have.
		}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.mission, nil
}

// Status reports whether a recording is running, for how long, and how many
// clicks were captured so far.
func (r *Recorder) Status() (running bool, elapsedMs int64, steps int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.running {
		elapsedMs = time.Since(r.started).Milliseconds()
	}
	if r.mission != nil {
		steps = len(r.mission.Steps)
	}
	return r.running, elapsedMs, steps
}

// ── Storage ──────────────────────────────────────────────────────────────

// missionNameRegEx keeps mission file names filesystem-safe.
var missionNameRegEx = regexp.MustCompile(`[^a-zA-Z0-9\-_ ]`)

// SanitizeName makes a user-provided mission name safe for the filesystem.
func SanitizeName(name string) string {
	name = strings.TrimSpace(missionNameRegEx.ReplaceAllString(name, ""))
	if name == "" {
		name = "Mission " + time.Now().Format("2006-01-02 15:04:05")
	}
	if len(name) > 80 {
		name = name[:80]
	}
	return name
}

// missionPath builds the JSON file path for a mission inside dir.
func missionPath(dir, name string) string {
	return filepath.Join(dir, SanitizeName(name)+".json")
}

// SaveMission writes a mission as JSON with 0600 permissions.
func SaveMission(dir string, m *Mission) error {
	if m == nil {
		return fmt.Errorf("nil mission")
	}
	m.Name = SanitizeName(m.Name)
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(missionPath(dir, m.Name), data, 0600)
}

// MissionInfo is the list-view metadata of a saved mission.
type MissionInfo struct {
	Name       string    `json:"name"`
	CreatedAt  time.Time `json:"created_at"`
	DurationMs int64     `json:"duration_ms"`
	Steps      int       `json:"steps"`
}

// ListMissions returns every saved mission sorted by creation time (newest
// first). Missing or malformed files are skipped, never fatal.
func ListMissions(dir string) []MissionInfo {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	infos := []MissionInfo{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		var m Mission
		if json.Unmarshal(data, &m) != nil {
			continue
		}
		infos = append(infos, MissionInfo{
			Name:       m.Name,
			CreatedAt:  m.CreatedAt,
			DurationMs: m.DurationMs,
			Steps:      len(m.Steps),
		})
	}
	sort.Slice(infos, func(i, j int) bool { return infos[i].CreatedAt.After(infos[j].CreatedAt) })
	return infos
}

// LoadMission reads one mission by name.
func LoadMission(dir, name string) (*Mission, error) {
	data, err := os.ReadFile(missionPath(dir, name))
	if err != nil {
		return nil, fmt.Errorf("mission %q not found", name)
	}
	var m Mission
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("mission %q is corrupted: %w", name, err)
	}
	return &m, nil
}

// DeleteMission removes a saved mission file.
func DeleteMission(dir, name string) error {
	err := os.Remove(missionPath(dir, name))
	if err != nil {
		return fmt.Errorf("mission %q not found", name)
	}
	return nil
}

// ── Replay ───────────────────────────────────────────────────────────────

// Replay speed presets: the glide profile and how fast recorded pauses are
// replayed. 🐢 Chill keeps the human rhythm with stealthy glides,
// 🐇 Normal mirrors the recording, ⚡ Turbo compresses pauses to 40%.
type Speed string

const (
	SpeedChill  Speed = "chill"
	SpeedNormal Speed = "normal"
	SpeedTurbo  Speed = "turbo"
)

// ReplaySummary aggregates one full mission playback.
type ReplaySummary struct {
	Mission    string            `json:"mission"`
	Speed      Speed             `json:"speed"`
	Total      int               `json:"total_steps"`
	OK         int               `json:"ok"`
	Failed     int               `json:"failed"`
	DurationMs int64             `json:"duration_ms"`
	Results    []*core.ActResult `json:"results"`
}

// replayProfile maps a replay speed to a Ghost Glide profile and pause factor.
func replayProfile(s Speed) (string, float64, error) {
	switch s {
	case SpeedChill:
		return core.ProfileStealth, 1.5, nil
	case "", SpeedNormal:
		return core.ProfileNormal, 1.0, nil
	case SpeedTurbo:
		return core.ProfileFast, 0.4, nil
	default:
		return "", 0, fmt.Errorf("unknown replay speed %q (want chill, normal or turbo)", s)
	}
}

// ReplayMission plays a recorded mission through the deterministic Zero-AI
// engine: every step is a raw-pixel click executed with a CORDIC Bézier
// Ghost Glide. Recorded pauses are scaled by the speed factor (capped at
// 3s) and every step honours the emergency stop.
func ReplayMission(ctx context.Context, cfg *config.AppConfig, m machine.Machine, mission *Mission, speed Speed, log func(string)) (*ReplaySummary, error) {
	profile, factor, err := replayProfile(speed)
	if err != nil {
		return nil, err
	}
	if mission == nil || len(mission.Steps) == 0 {
		return nil, fmt.Errorf("mission has no recorded steps")
	}

	// Deterministic start: the screen center when a capture is possible.
	curX, curY := 0, 0
	if img, err := m.Capture(); err == nil {
		b := img.Bounds()
		curX, curY = b.Dx()/2, b.Dy()/2
	}

	summary := &ReplaySummary{Mission: mission.Name, Speed: speed, Total: len(mission.Steps)}
	started := time.Now()

	for i, step := range mission.Steps {
		if err := ctx.Err(); err != nil {
			return summary, fmt.Errorf("replay cancelled at step %d: %w", i+1, err)
		}

		// Replay the natural human pause, scaled by the speed factor.
		pause := time.Duration(float64(step.DelayMs)*factor) * time.Millisecond
		if pause > 3*time.Second {
			pause = 3 * time.Second
		}
		if i == 0 {
			// The first pause mirrors "time from record start to first click".
			if pause > time.Second {
				pause = time.Second
			}
		}
		if pause > 0 {
			select {
			case <-ctx.Done():
				return summary, fmt.Errorf("replay cancelled during pause: %w", ctx.Err())
			case <-time.After(pause):
			}
		}

		if log != nil {
			log(fmt.Sprintf("[REPLAY] step %d/%d: click @(%d,%d)", i+1, len(mission.Steps), step.X, step.Y))
		}

		res, err := core.RunDeterministicAct(cfg, m, core.ActRequest{
			X:       step.X,
			Y:       step.Y,
			Action:  "click",
			Profile: profile,
		}, curX, curY)
		if err != nil {
			summary.Failed++
			return summary, fmt.Errorf("step %d failed: %w", i+1, err)
		}
		summary.Results = append(summary.Results, res)
		if res.Status != "success" {
			summary.Failed++
			return summary, fmt.Errorf("step %d aborted: %s (%s)", i+1, res.Status, res.Message)
		}
		summary.OK++
		curX, curY = res.X, res.Y
	}

	summary.DurationMs = time.Since(started).Milliseconds()
	return summary, nil
}
