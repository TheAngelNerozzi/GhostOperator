// GhostOperator v2.0 — the pure Go desktop pet.
//
// A tiny (<3MB), zero-dependency ghost that floats over your screen,
// chases your mouse with Bézier physics, naps on your taskbar when you
// go idle, and playfully steals your cursor when you go AFK. Double-click
// the exe and it appears — no console window, no terminal, no setup.
//
// Windows binaries are compiled with:
//
//	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 \
//	  go build -ldflags "-s -w -H=windowsgui" -o dist/GhostOperator.exe ./cmd/ghost
package main

import (
	"fmt"
	"os"

	"github.com/TheAngelNerozzi/ghostoperator/internal/pet"
)

func main() {
	if err := pet.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "👻 GhostOperator:", err)
		os.Exit(1)
	}
}
