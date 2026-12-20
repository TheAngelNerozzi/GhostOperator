// GhostOperator — a minimal Windows desktop pet: an 88x88 winking ghost
// glides above your cursor at 60 FPS; right-click it for skins, cursor
// tricks and the Supporter Pack. Pure Go, one dependency, no console window.
package main

import "os"

func main() {
	for _, a := range os.Args[1:] {
		if a == "--supporter-demo" {
			demoMode = true // preview all skins/tricks, never persisted
		}
	}
	if err := run(); err != nil {
		os.Stderr.WriteString("👻 GhostOperator: " + err.Error() + "\n")
		os.Exit(1)
	}
}
