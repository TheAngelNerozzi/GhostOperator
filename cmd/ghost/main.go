// GhostOperator — an ultra-minimal Windows desktop pet: an 88x88 winking
// ghost glides above your cursor at 60 FPS; right-click it to steal your
// cursor for four seconds, or to exit.
package main

import "os"

func main() {
	if err := run(); err != nil {
		os.Stderr.WriteString("👻 GhostOperator: " + err.Error() + "\n")
		os.Exit(1)
	}
}
