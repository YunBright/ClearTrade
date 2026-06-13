package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/spf13/cobra"
)

var openLogsCmd = &cobra.Command{
	Use:   "open-logs",
	Short: "Open the logs/ directory in the system file explorer",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := loadConfig()
		if err != nil {
			return err
		}
		if err := cfg.EnsureDirs(); err != nil {
			return err
		}
		abs, err := filepath.Abs(cfg.LogsDir)
		if err != nil {
			return err
		}
		fmt.Printf("logs directory: %s\n", abs)

		var c *exec.Cmd
		switch runtime.GOOS {
		case "windows":
			c = exec.Command("cmd", "/c", "start", "", abs)
		case "darwin":
			c = exec.Command("open", abs)
		default:
			c = exec.Command("xdg-open", abs)
		}
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
		if err := c.Run(); err != nil {
			// Opening a file explorer isn't fatal — just print
			// the path so the user can navigate manually.
			fmt.Fprintf(os.Stderr, "[devctl] could not open file explorer: %v\n", err)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(openLogsCmd)
}
