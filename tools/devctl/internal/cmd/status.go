package cmd

import (
	"github.com/YunBright/ClearTrade/tools/devctl/internal/orchestrator"
	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show what's running (backend, frontend, postgres, redis) and on which ports",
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
		return o.Status(cmd.Context())
	},
}

func init() {
	rootCmd.AddCommand(statusCmd)
}
