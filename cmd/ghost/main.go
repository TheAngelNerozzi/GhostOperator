// GhostOperator — a minimal Windows desktop pet: an 88x88 winking ghost
// glides above your cursor at 60 FPS; right-click it (or press Ctrl+Alt+G /
// use the tray icon) for skins, cursor tricks and the Supporter Pack, or run
// `GhostOperator.exe --unlock GHOST-XXXX-YYYY` to activate from the CLI.
// Pure Go, one dependency, no console window.
package main

import "os"

func main() {
	args := os.Args[1:]
	for _, a := range args {
		if a == "--supporter-demo" {
			demoMode = true // preview all skins/tricks, never persisted
		}
	}
	// `GhostOperator.exe --unlock GHOST-XXXX-YYYY`: one-second Supporter Pack
	// activation from PowerShell/Run, same offline check as the menu path.
	if len(args) > 0 && args[0] == "--unlock" {
		if len(args) != 2 {
			cliNotify(false, "Usage: GhostOperator.exe --unlock GHOST-XXXX-YYYY")
			os.Exit(2)
		}
		cliUnlock(args[1])
		return
	}
	if err := run(); err != nil {
		os.Stderr.WriteString("👻 GhostOperator: " + err.Error() + "\n")
		os.Exit(1)
	}
}
