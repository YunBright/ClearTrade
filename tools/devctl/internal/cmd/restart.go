package cmd

import (
	"fmt"

	"github.com/YunBright/ClearTrade/tools/devctl/internal/orchestrator"
	"github.com/spf13/cobra"
)

var restartCmd = &cobra.Command{
	Use:   "restart <service>",
	Short: "Restart one service (backend rebuilds + restarts; postgres/redis just restarts)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := loadConfig()
		if err != nil {
			return err
		}
		svc := args[0]
		valid := false
		for _, s := range cfg.Services() {
			if s == svc {
				valid = true
				break
			}
		}
		if !valid {
			return fmt.Errorf("unknown service %q (want one of %v)", svc, cfg.Services())
		}
		o, err := orchestrator.New(cfg)
		if err != nil {
			return err
		}
		defer o.Close()
		return o.Restart(cmd.Context(), svc)
	},
}

func init() {
	rootCmd.AddCommand(restartCmd)
}
