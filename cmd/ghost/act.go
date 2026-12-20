package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/TheAngelNerozzi/ghostoperator/internal/core"
	"github.com/TheAngelNerozzi/ghostoperator/pkg/config"
	"github.com/spf13/cobra"
)

var (
	actCell    string
	actXY      string
	actAction  string
	actText    string
	actProfile string

	runNoAI bool
)

// screenCenter returns a deterministic starting point for the first Ghost
// Glide of a CLI session (the Machine interface does not expose the current
// cursor position).
func screenCenter(cfg *config.AppConfig) (int, int) {
	if img, err := m.Capture(); err == nil {
		b := img.Bounds()
		return b.Dx() / 2, b.Dy() / 2
	}
	return 0, 0
}

// printActResult renders the Zero-AI telemetry block on stdout.
func printActResult(res *core.ActResult) {
	fmt.Println("\n\033[1;36m  ⚡ ZERO-AI PURE MATH MODE (no Ollama required)\033[0m")
	fmt.Printf("  Action      : %s\n", res.Action)
	if res.Cell != "" {
		fmt.Printf("  Grid cell   : %s\n", res.Cell)
	}
	fmt.Printf("  Target      : (%d, %d)\n", res.X, res.Y)
	fmt.Printf("  Speed       : %s\n", res.Profile)
	fmt.Printf("  CORDIC path : %d Bezier waypoints\n", res.Steps)
	fmt.Printf("  Duration    : %dms\n", res.DurationMs)
	if res.Grid != "" {
		fmt.Printf("  Grid        : %s\n", res.Grid)
	}
	if res.Message != "" {
		fmt.Printf("  Note        : %s\n", res.Message)
	}
	switch res.Status {
	case "success":
		fmt.Println("\n  \033[1;32m✅ Deterministic action executed.\033[0m")
	case "interrupted":
		fmt.Println("\n  \033[1;33m🛑 Glide interrupted (emergency stop).\033[0m")
	default:
		fmt.Println("\n  \033[1;31m❌ Action failed.\033[0m")
	}
}

var actCmd = &cobra.Command{
	Use:   "act",
	Short: "Execute one deterministic CORDIC Bezier action (Zero-AI, no Ollama)",
	SilenceUsage: true,
	Long: `Execute a single deterministic Ghost Glide action via pure Grid Vision
math and the CORDIC cubic Bezier executor. Never contacts Ollama.

Target: --cell J14 (Grid Vision alphanumeric cell) or --xy "960,540" pixels.
Action: click (default), double_click or type (type requires --text).
Profile: fast (~48ms), normal (~96ms, default) or stealth (~200ms).`,
	Example: `  ghost act --cell J14 --action click --profile stealth
  ghost act --xy "960,540" --action double_click --profile fast
  ghost act --cell B4 --action type --text "hello world"`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := config.Load()
		req := core.ActRequest{
			Cell:    actCell,
			Action:  actAction,
			Text:    actText,
			Profile: actProfile,
		}
		if actCell == "" {
			if actXY == "" {
				return fmt.Errorf("no target: pass --cell J14 or --xy \"960,540\"")
			}
			var err error
			req.X, req.Y, err = core.ParseXY(actXY)
			if err != nil {
				return err
			}
		}

		startX, startY := screenCenter(cfg)
		res, err := core.RunDeterministicAct(cfg, m, req, startX, startY)
		if err != nil {
			return err
		}
		printActResult(res)
		if res.Status != "success" {
			os.Exit(1)
		}
		return nil
	},
}

var runCmd = &cobra.Command{
	Use:   "run <workflow.yaml>",
	Short: "Run a deterministic Zero-AI workflow file (--no-ai)",
	SilenceUsage: true,
	Long: `Execute a workflow of deterministic Ghost Glide actions without any AI.

The file is a minimal YAML list of steps (cell/xy, action, text, profile):

  # workflow.yaml
  - cell: J14
    action: click
    profile: stealth
  - action: type
    text: ghost operator online
    profile: fast

Pass --no-ai to execute the steps purely with Grid Vision math and the
CORDIC Bezier executor. AI-assisted workflow planning is not part of this
build: the flag is required so scripts never silently depend on Ollama.`,
	Example: `  ghost run workflow.yaml --no-ai`,
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if !runNoAI {
			return fmt.Errorf("AI-assisted workflows are not available in this build: pass --no-ai for deterministic execution")
		}

		cfg := config.Load()

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		sigs := make(chan os.Signal, 1)
		signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
		go func() {
			<-sigs
			fmt.Println("\n\033[1;33m[SIGNAL]\033[0m Interrupción recibida. Cancelando workflow...")
			cancel()
		}()

		log := func(s string) {
			fmt.Printf("\033[1;32m[MISSION]\033[0m %s\n", s)
		}
		fmt.Println("\n\033[1;36m  ⚡ ZERO-AI WORKFLOW (pure CORDIC engine, no Ollama)\033[0m")
		summary, err := core.RunWorkflow(ctx, cfg, m, args[0], log)
		if summary != nil {
			fmt.Printf("\n  Steps: %d | OK: %d | Failed: %d | Total: %dms\n",
				summary.Total, summary.OK, summary.Failed, summary.DurationMs)
		}
		if err != nil {
			return err
		}
		fmt.Println("\n  \033[1;32m✅ Workflow completado.\033[0m")
		return nil
	},
}

func init() {
	actCmd.Flags().StringVar(&actCell, "cell", "", "Grid Vision alphanumeric cell to act on (e.g. J14)")
	actCmd.Flags().StringVar(&actXY, "xy", "", "Raw pixel target \"X,Y\" (used when --cell is empty)")
	actCmd.Flags().StringVar(&actAction, "action", "click", "Action: click | double_click | type")
	actCmd.Flags().StringVar(&actText, "text", "", "Text to type (required by --action type)")
	actCmd.Flags().StringVar(&actProfile, "profile", "normal", "Ghost Glide speed profile: fast | normal | stealth")
	runCmd.Flags().BoolVar(&runNoAI, "no-ai", false, "Execute the workflow deterministically without Ollama (required)")
	rootCmd.AddCommand(actCmd)
	rootCmd.AddCommand(runCmd)
}
