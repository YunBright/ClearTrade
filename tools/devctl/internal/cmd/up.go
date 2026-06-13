package cmd

import (
	"github.com/YunBright/ClearTrade/tools/devctl/internal/orchestrator"
	"github.com/spf13/cobra"
)

var upCmd = &cobra.Command{
	Use:   "up",
	Short: "Bring up postgres + redis, build & start the backend, and serve the frontend",
	Long: `devctl up starts the entire local development stack:

  1. docker compose up -d postgres redis (waits for healthy)
  2. go build -o backend/bin/api ./cmd/api
  3. runs the backend binary natively with .env loaded
  4. starts ` + "`npm start`" + ` in frontend/tradewind (which runs ` + "`ng serve`" + `)
  5. watches backend/**/*.go and rebuilds + restarts on save

It blocks until you press Ctrl+C, at which point everything is
gracefully stopped. Use ` + "`devctl down`" + ` to stop without bringing it up.`,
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

		ctx, cancel := orchestrator.WithSignals(cmd.Context())
		defer cancel()
		return o.Up(ctx)
	},
}

func init() {
	rootCmd.AddCommand(upCmd)
}
