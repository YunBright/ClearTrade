package cmd

import (
	"github.com/YunBright/ClearTrade/tools/devctl/internal/orchestrator"
	"github.com/spf13/cobra"
)

var (
	downVolumes bool
)

var downCmd = &cobra.Command{
	Use:   "down",
	Short: "Stop the backend, frontend, and (by default, gracefully) the docker data services",
	Long: `devctl down stops everything devctl up started.

  - kills the backend and frontend child processes
  - stops the postgres + redis containers (data is preserved)

Pass --volumes to also drop the docker volumes (full reset).`,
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
		return o.Down(cmd.Context(), downVolumes)
	},
}

func init() {
	downCmd.Flags().BoolVar(&downVolumes, "volumes", false, "also drop the docker volumes (irreversible)")
	rootCmd.AddCommand(downCmd)
}
