package core

import (
	"context"
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/TheAngelNerozzi/ghostoperator/internal/machine"
	"github.com/TheAngelNerozzi/ghostoperator/pkg/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// simMachine captures a synthetic frame and records whether any user input
// was ever synthesized (simulation mode must never act).
type simMachine struct {
	img     *image.RGBA
	moved   bool
	clicked bool
}

func newSimMachine() *simMachine {
	img := image.NewRGBA(image.Rect(0, 0, 320, 240))
	img.Set(100, 100, color.RGBA{R: 255, A: 255})
	return &simMachine{img: img}
}

func (m *simMachine) Capture() (image.Image, error) { return m.img, nil }
func (m *simMachine) Move(x, y int) error           { m.moved = true; return nil }
func (m *simMachine) Click(x, y int) error          { m.clicked = true; return nil }
func (m *simMachine) DoubleClick(x, y int) error    { m.clicked = true; return nil }
func (m *simMachine) Type(text string) error        { return nil }
func (m *simMachine) IsInterrupted() bool           { return false }
func (m *simMachine) ResetIntervention()            {}

var _ machine.Machine = (*simMachine)(nil)

func TestParseGridDensity(t *testing.T) {
	cases := []struct {
		in   string
		rows int
		cols int
	}{
		{"20x20", 20, 20},
		{"12x12", 12, 12},
		{"8x8", 8, 8},
		{"", 20, 20},        // empty -> default
		{"garbage", 20, 20}, // unparsable -> default
		{"0x0", 20, 20},     // non-positive -> default
		{"100x100", 50, 50}, // clamped to the safety cap
	}
	for _, tc := range cases {
		rows, cols := ParseGridDensity(tc.in)
		assert.Equal(t, tc.rows, rows, "rows for %q", tc.in)
		assert.Equal(t, tc.cols, cols, "cols for %q", tc.in)
	}
}

func TestRunSimulationMission_GracefulDiagnostics(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	cfg := config.Load()
	cfg.OllamaEndpoint = "http://127.0.0.1:1"
	m := newSimMachine()

	logs := []string{}
	err := RunSimulationMission(context.Background(), cfg, m, "the search box", func(s string) {
		logs = append(logs, s)
	})

	require.NoError(t, err, "simulation mission must not fail on a healthy capture pipeline")
	assert.False(t, m.moved, "simulation must never move the mouse")
	assert.False(t, m.clicked, "simulation must never click")

	joined := strings.Join(logs, "\n")
	assert.Contains(t, joined, "[SIMULATION]", "logs must announce simulation mode")
	assert.Contains(t, joined, "320x240", "logs must report the detected screen resolution")
	assert.Contains(t, joined, "Grid Vision", "logs must report grid diagnostics")
	assert.Contains(t, joined, "ollama.com/download", "logs must guide the user to fix the setup")
}
