package cmd

import (
	"context"
	"fmt"
	"os"
	"sync"

	"github.com/YunBright/ClearTrade/tools/devctl/internal/logs"
	"github.com/spf13/cobra"
)

var (
	logsFollow bool
	logsFilter string
)

var logsCmd = &cobra.Command{
	Use:   "logs <service>",
	Short: "Tail logs for backend, frontend, postgres, or redis (use 'all' for everything)",
	Long: `devctl logs reads the per-service log files under <root>/logs/.

Examples:
  devctl logs backend -f
  devctl logs frontend --filter ERROR
  devctl logs all -f
  devctl logs postgres`,
	Args: cobra.ExactArgs(1),
	RunE: runLogs,
}

func init() {
	logsCmd.Flags().BoolVarP(&logsFollow, "follow", "f", false, "keep tailing as new lines arrive")
	logsCmd.Flags().StringVar(&logsFilter, "filter", "", "case-insensitive substring filter")
	rootCmd.AddCommand(logsCmd)
}

func runLogs(cmd *cobra.Command, args []string) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	store := logs.New(cfg.LogsDir)
	if err := cfg.EnsureDirs(); err != nil {
		return err
	}
	// Touch the log files we'll be tailing so a `devctl logs <svc>`
	// before `devctl up` doesn't error out — and so file handles
	// resolve cleanly.
	svc := args[0]
	services := cfg.Services()
	if svc != "all" {
		valid := false
		for _, s := range services {
			if s == svc {
				valid = true
				break
			}
		}
		if !valid {
			return fmt.Errorf("unknown service %q (want one of %v, or 'all')", svc, append(services, "all"))
		}
		services = []string{svc}
	}
	if err := store.EnsureAll(services); err != nil {
		return err
	}

	ctx, cancel := context.WithCancel(cmd.Context())
	defer cancel()

	// Cancel on Ctrl+C so the tailers exit cleanly.
	go func() {
		<-ctx.Done()
	}()

	var wg sync.WaitGroup
	for _, s := range services {
		s := s
		wg.Add(1)
		go func() {
			defer wg.Done()
			tailOne(ctx, store, s, logsFollow, logsFilter)
		}()
	}
	wg.Wait()
	return nil
}

func tailOne(ctx context.Context, store *logs.Store, service string, follow bool, filter string) {
	tailer := &logs.Tailer{
		Path:   store.Path(service),
		Filter: filter,
		Out:    os.Stdout,
	}
	if err := tailer.Run(ctx, !follow); err != nil {
		// File may not exist yet (service never started). That's
		// fine — emit a hint and exit.
		if os.IsNotExist(err) {
			fmt.Fprintf(os.Stderr, "[devctl] no log file for %s yet (start it with `devctl up`)\n", service)
			return
		}
		fmt.Fprintf(os.Stderr, "[devctl] tail %s: %v\n", service, err)
	}
}
