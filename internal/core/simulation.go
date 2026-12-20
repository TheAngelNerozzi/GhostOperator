package core

import (
	"context"
	"fmt"
	"time"

	"github.com/TheAngelNerozzi/ghostoperator/internal/machine"
	"github.com/TheAngelNerozzi/ghostoperator/internal/vision"
	"github.com/TheAngelNerozzi/ghostoperator/pkg/config"
)

// ParseGridDensity parses a "ROWSxCOLS" density string, clamping it to safe
// bounds. Invalid or empty values fall back to the 20x20 default.
func ParseGridDensity(density string) (rows, cols int) {
	rows, cols = 20, 20
	if n, _ := fmt.Sscanf(density, "%dx%d", &rows, &cols); n != 2 || rows <= 0 || cols <= 0 {
		rows, cols = 20, 20
	}
	if rows > 50 {
		rows = 50
	}
	if cols > 50 {
		cols = 50
	}
	return rows, cols
}

// RunSimulationMission executes a hardware-only diagnostic mission used when
// the local VLM (Ollama) is unreachable. It captures the screen, applies the
// alphanumeric Grid Vision overlay and reports diagnostics WITHOUT executing
// any mouse/keyboard action, so a fresh machine without Ollama still gets a
// graceful, useful response instead of a crash or a silent exit.
func RunSimulationMission(ctx context.Context, cfg *config.AppConfig, m machine.Machine, intent string, log func(string)) error {
	start := time.Now()
	metrics := PulseMetrics{}

	log("🧪 [SIMULATION] Ollama no disponible. Ejecutando diagnostico visual local sin IA (Modo Simulacion/Fallback).")
	if intent != "" {
		log("🧪 [SIMULATION] Objetivo solicitado (pendiente de IA): " + intent)
	}

	// Phase 1: EYE (capture only)
	captureStart := time.Now()
	img, err := m.Capture()
	if err != nil {
		return fmt.Errorf("simulation capture failed: %w", err)
	}
	metrics.CaptureTime = time.Since(captureStart)

	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	bounds := img.Bounds()
	log(fmt.Sprintf("🖥️ [SIMULATION] Resolucion de pantalla detectada: %dx%d", bounds.Dx(), bounds.Dy()))

	// Phase 2: Grid Vision overlay diagnostics (no VLM inference)
	visionStart := time.Now()
	rows, cols := ParseGridDensity(cfg.GridDensity)

	// Weak hardware: cap density like PhantomPulse fallback does.
	if cfg.HardwareFallback || (cfg.FallbackAutoDetect && DetectHardwareProfile().IsWeak) {
		if rows > 12 {
			rows, cols = 12, 12
		}
	}

	gridData, err := vision.DrawGrid(img, vision.GridConfig{Rows: rows, Cols: cols})
	if err != nil {
		return fmt.Errorf("simulation grid generation failed: %w", err)
	}
	metrics.VisionTime = time.Since(visionStart)

	if err := vision.SaveDebugFrame(gridData); err != nil {
		log(fmt.Sprintf("debug frame save failed: %v", err))
	}

	log(fmt.Sprintf("🔢 [SIMULATION] Grid Vision activa: %dx%d (%d celdas). Etiquetas: A1...%s%d.",
		rows, cols, rows*cols, columnAlias(cols), rows))

	// Phase 3: NO ARM — in simulation mode no user input is ever synthesized.
	metrics.TotalTime = time.Since(start)
	log(fmt.Sprintf("⏱️ [SIMULATION] Diagnostico en %dms (Captura: %dms, Grid: %dms).",
		metrics.TotalTime.Milliseconds(),
		metrics.CaptureTime.Milliseconds(),
		metrics.VisionTime.Milliseconds()))
	log("ℹ️ [SIMULATION] Ninguna accion fue ejecutada. Instala Ollama (https://ollama.com/download) y ejecuta 'ollama pull moondream' para activar el control AI completo.")

	return nil
}

// columnAlias returns the Excel-style label of a 1-based column index (used
// only for human-readable diagnostics).
func columnAlias(col int) string {
	if col < 1 {
		return "A"
	}
	label := ""
	for col > 0 {
		col--
		label = string(rune('A'+(col%26))) + label
		col /= 26
	}
	return label
}
