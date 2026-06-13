// Package ui is the small set of terminal niceties devctl uses: a
// banner printed at `devctl up`, a spinner for waiting on health
// checks, and a colour helper. We deliberately keep it tiny.
package ui

import (
	"fmt"

	"github.com/fatih/color"
)

// Banner prints a short ASCII art banner plus the resolved service
// URLs.
func Banner(frontendPort, backendPort, postgresPort, redisPort int) {
	c := color.New(color.FgCyan, color.Bold)
	_, _ = c.Println("╔══════════════════════════════════════════════════╗")
	_, _ = c.Println("║                devctl — local dev                ║")
	_, _ = c.Println("╚══════════════════════════════════════════════════╝")
	fmt.Println()
	green := color.New(color.FgGreen, color.Bold)
	dim := color.New(color.FgWhite)
	_, _ = green.Printf("  frontend  →  http://localhost:%d\n", frontendPort)
	_, _ = green.Printf("  backend   →  http://localhost:%d/api/v1\n", backendPort)
	_, _ = dim.Printf("  postgres  →  localhost:%d  (cleartrade / cleartrade)\n", postgresPort)
	_, _ = dim.Printf("  redis     →  localhost:%d\n", redisPort)
	fmt.Println()
	_, _ = dim.Println("  logs:    devctl logs <backend|frontend|postgres|redis>")
	_, _ = dim.Println("  stop:    devctl down")
	fmt.Println()
}
