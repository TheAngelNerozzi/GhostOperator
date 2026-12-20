package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/TheAngelNerozzi/ghostoperator/internal/core"
	"github.com/TheAngelNerozzi/ghostoperator/internal/input"
	"github.com/TheAngelNerozzi/ghostoperator/internal/llm"
	"github.com/TheAngelNerozzi/ghostoperator/internal/machine"
	"github.com/TheAngelNerozzi/ghostoperator/internal/mcp"
	"github.com/TheAngelNerozzi/ghostoperator/pkg/config"
	"github.com/TheAngelNerozzi/ghostoperator/pkg/ui"
	"github.com/spf13/cobra"
)

const version = "1.6.0-alpha"

var m machine.Machine = machine.NewNativeMachine()

var (
	mcpMode   bool
	noBrowser bool
)

var rootCmd = &cobra.Command{
	Use:     "ghost",
	Version: version,
	Short:   "GhostOperator (GO) - Visual Automation Agent",
	Long: `GhostOperator is a high-performance, local-first visual automation agent.
Powered by Grid Vision System™ and Ollama for sub-pixel AI precision.

Run without arguments to launch the local dashboard on http://127.0.0.1:7474
(the default browser opens automatically; pass --no-browser to skip that in
headless/CI environments), or pass --mcp to expose GhostOperator as a Model
Context Protocol (MCP) server over stdio for Claude Code, Cursor and Windsurf.`,
	Run: func(cmd *cobra.Command, args []string) {
		if mcpMode {
			runMCPServer()
			return
		}
		if len(args) == 0 {
			launchGUI()
			return
		}
		cmd.Help()
	},
}

var startCmd = &cobra.Command{
	Use:   "start",
	Short: "Correr GhostOperator en modo terminal",
	Run: func(cmd *cobra.Command, args []string) {
		mission := "10x10"
		if len(args) > 0 {
			mission = args[0]
		}

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		sigs := make(chan os.Signal, 1)
		signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
		go func() {
			<-sigs
			fmt.Println("\n\033[1;33m[SIGNAL]\033[0m Interrupción recibida. Cancelando misión...")
			cancel()
		}()

		err := startAgentWithContext(ctx, mission, nil)
		if err != nil {
			fmt.Printf("❌ Error en misión: %v\n", err)
		}

		fmt.Println("👻 GhostOperator finalizado.")
	},
}

func startAgent(mission string, uiLog func(string)) error {
	return startAgentWithContext(context.Background(), mission, uiLog)
}

func startAgentWithContext(ctx context.Context, mission string, uiLog func(string)) error {
	cfg := config.Load()

	// Stream mission status to stdout and (when running under the dashboard)
	// to the SSE log.
	missionLog := func(s string) {
		fmt.Printf("\033[1;32m[MISSION]\033[0m %s\n", s)
		if uiLog != nil {
			uiLog(s)
		}
	}

	// Auto-detect weak hardware and enable fallback mode
	if cfg.FallbackAutoDetect {
		profile := core.DetectHardwareProfile()
		if profile.IsWeak && !cfg.HardwareFallback {
			cfg.HardwareFallback = true
			missionLog("\033[1;33m[FALLBACK]\033[0m Hardware débil detectado. Budget aumentado.")
		}
	}

	// Always verify Ollama is reachable before starting any mission.
	// If it cannot be reached, never exit or panic: run a graceful
	// Simulation/Fallback diagnostic mission instead.
	if !core.CheckOllamaReady(cfg.OllamaEndpoint) {
		fmt.Println("\n\033[1;33m  ⚠️  Ollama no detectado en " + cfg.OllamaEndpoint + ". Intentando iniciarlo...\033[0m")
		if !core.EnsureOllamaRunning() {
			fmt.Println("\n\033[1;33m  ╔══════════════════════════════════════════════════════════╗")
			fmt.Println("  ║  🧪  MODO SIMULACIÓN / FALLBACK ACTIVADO                  ║")
			fmt.Println("  ╠══════════════════════════════════════════════════════════╣")
			fmt.Println("  ║  Ollama no está disponible, pero GhostOperator sigue      ║")
			fmt.Println("  ║  funcionando con diagnósticos locales (sin acciones).     ║")
			fmt.Println("  ║                                                          ║")
			fmt.Println("  ║  Para activar la visión AI completa:                      ║")
			fmt.Println("  ║   1. Instala Ollama: https://ollama.com/download          ║")
			fmt.Println("  ║   2. Ejecuta: ollama pull moondream                       ║")
			fmt.Println("  ╚══════════════════════════════════════════════════════════╝")
			fmt.Println()
			missionLog("⚠️ Ollama no disponible — entrando en MODO SIMULACIÓN/FALLBACK (diagnóstico sin IA, sin acciones).")
			return core.RunSimulationMission(ctx, cfg, m, mission, missionLog)
		}
	}

	client, err := llm.NewVisionClient(cfg.OllamaEndpoint, cfg.OllamaModel)
	if err != nil {
		missionLog(fmt.Sprintf("❌ Error conectando con Ollama: %v. Activando MODO SIMULACIÓN/FALLBACK.", err))
		return core.RunSimulationMission(ctx, cfg, m, mission, missionLog)
	}

	orch := &core.Orchestrator{
		Vision:  client,
		Machine: m,
		Config:  cfg,
	}

	err = orch.ProcessMission(ctx, mission, missionLog)
	if err != nil {
		return fmt.Errorf("MISSION_FAILED: %w", err)
	}
	return nil
}

func launchGUI() {
	cfg := config.Load()

	// Graceful startup: probe Ollama once. If it is unreachable, keep booting
	// the dashboard in Simulation / Fallback Mode (the UI shows a clean setup
	// banner driven by /api/health). Never exit or panic on a fresh machine.
	if !core.CheckOllamaReady(cfg.OllamaEndpoint) {
		fmt.Println("\n\033[1;33m  ⚠️  Ollama no detectado en 127.0.0.1:11434 (o modelo ausente).\033[0m")
		fmt.Println("  🧪 El dashboard arrancará en MODO SIMULACIÓN / FALLBACK.")
		fmt.Println("     Para activar la visión AI completa:")
		fmt.Println("       1. Instala Ollama: https://ollama.com/download")
		fmt.Println("       2. Ejecuta: ollama pull moondream")
		fmt.Println()
	}

	ui.ShowDashboard(version, cfg, m, startAgent, !noBrowser)
}

// runMCPServer starts the Model Context Protocol stdio server.
//
// JSON-RPC 2.0 must own stdout: the real stdout file handle is reserved for
// protocol responses and the process-wide os.Stdout is redirected to stderr,
// so every fmt.Print* in the codebase (banners, machine actions, updaters)
// is diverted away from the protocol stream.
func runMCPServer() {
	protocolOut := os.Stdout // real stdout fd, reserved for JSON-RPC
	os.Stdout = os.Stderr    // divert all library chatter to stderr

	cfg := config.Load()

	var visionClient *llm.VisionClient
	if client, err := llm.NewVisionClient(cfg.OllamaEndpoint, cfg.OllamaModel); err == nil {
		visionClient = client
	} else {
		fmt.Fprintf(os.Stderr, "[MCP] Ollama endpoint invalid (%v). Tools will run in Simulation/Fallback mode until Ollama is reachable.\n", err)
	}

	srv := mcp.NewServer(version, cfg, m, visionClient)
	fmt.Fprintf(os.Stderr, "[MCP] GhostOperator v%s stdio server ready (tools: visual_inspect_and_act, get_visual_status)\n", version)

	if err := srv.Serve(os.Stdin, protocolOut, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "[MCP] server stopped: %v\n", err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(startCmd)
	rootCmd.Flags().BoolVar(&mcpMode, "mcp", false, "Run as Model Context Protocol (MCP) stdio server for Claude Code / Cursor / Windsurf")
	rootCmd.Flags().BoolVar(&noBrowser, "no-browser", false, "Do not auto-open the dashboard in the default browser (headless / CI)")
}

func main() {
	// Set DPI Awareness for Windows
	input.SetDPIAware()

	// 1. Check for Ollama + Moondream model (skipped in MCP mode: the protocol
	//    owns stdout and the handshake must answer immediately).
	if !mcpRequested() && core.IsFirstRun() {
		fmt.Println("\n\033[1;37m  👻 Bienvenido a GhostOperator v" + version + "\033[0m")
		fmt.Println("  Configuración inicial de IA Local...")

		if core.EnsureOllamaRunning() {
			cfg := config.Load()
			core.EnsureModel(cfg.OllamaModel)
			core.MarkSetupDone()
		}
		fmt.Println()
	}

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

// mcpRequested reports whether --mcp was passed on the command line. Cobra
// parses flags inside Execute(), but the first-run flow runs before that, so
// the check must happen directly against os.Args.
func mcpRequested() bool {
	for _, arg := range os.Args {
		if arg == "--mcp" {
			return true
		}
	}
	return false
}
