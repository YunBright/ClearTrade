package cmd

import (
	"fmt"
	"os"

	"github.com/YunBright/ClearTrade/tools/devctl/internal/orchestrator"
	"github.com/YunBright/ClearTrade/tools/devctl/internal/ui"
	"github.com/spf13/cobra"
)

var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Pre-flight checks: docker, go, node, .env, port availability",
	Long: `Run devctl doctor before bringing the stack up. It checks:

  - docker daemon is reachable
  - go (≥ 1.23) is on PATH
  - npm / node is on PATH
  - .env exists at the project root
  - ports 8080, 4200, 15432, 16379 are free`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := loadConfig()
		if err != nil {
			return err
		}
		o, err := orchestrator.New(cfg)
		if err != nil {
			return err
		}
		defer o.Close()
		checks, _ := o.Doctor(cmd.Context())
		failed := 0
		fmt.Fprintln(os.Stderr)
		for _, c := range checks {
			marker := ui.Success("✓")
			if !c.OK {
				marker = ui.Error("✗")
				failed++
			}
			fmt.Fprintf(os.Stderr, "  %s %-26s  %s\n", marker, c.Name, ui.Dim(c.Message))
		}
		fmt.Fprintln(os.Stderr)
		if failed > 0 {
			fmt.Fprintf(os.Stderr, "  %s %d check(s) failed — see hints above\n", ui.Error("✗"), failed)
			return fmt.Errorf("doctor found %d issue(s)", failed)
		}
		fmt.Fprintf(os.Stderr, "  %s all checks passed — run `devctl up`\n", ui.Success("✓"))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(doctorCmd)
}
