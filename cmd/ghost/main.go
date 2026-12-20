// GhostOperator — a minimal Windows desktop pet: an 88x88 winking ghost
// glides above your cursor at 60 FPS; right-click it (or press Ctrl+Alt+G /
// use the tray icon) for skins, cursor tricks and the Supporter Pack, or run
// `GhostOperator.exe --unlock GHOST-<PC>-<SIGNATURE>` to activate from the CLI.
// Pure Go, one dependency, no console window.
package main

import "os"

func main() {
	// `GhostOperator.exe --unlock GHOST-<PC>-<SIGNATURE>`: one-second Supporter
	// Pack activation from PowerShell/Run, same offline check as the menu path.
	if len(os.Args) > 1 && os.Args[1] == "--unlock" {
		if len(os.Args) != 3 {
			cliNotify(false, "Usage: GhostOperator.exe --unlock GHOST-<PC>-<SIGNATURE>")
			os.Exit(2)
		}
		cliUnlock(os.Args[2])
		return
	}
	if err := run(); err != nil {
		os.Stderr.WriteString("👻 GhostOperator: " + err.Error() + "\n")
		os.Exit(1)
	}
}
