// devctl is a one-shot local development orchestrator for ClearTrade.
// It brings up Postgres + Redis via docker compose, runs the Go backend natively
// (with hot-reload on file save), and runs `ng serve` for the Angular frontend.
//
// Usage:
//	devctl up              # start the whole stack
//	devctl down            # stop everything
//	devctl status          # show what's running
//	devctl logs <svc>      # tail logs for a service
//	devctl restart <svc>   # restart one service
//	devctl open-logs       # open the logs directory
//	devctl doctor          # pre-flight checks
package main

import (
	"fmt"
	"os"

	"github.com/YunBright/ClearTrade/tools/devctl/internal/cmd"
	"github.com/fatih/color"
)

func main() {
	if err := cmd.Execute(); err != nil {
		// cobra 配了 SilenceErrors,这里负责把错误打出来 ——
		// 否则像 "build 出错 / 二进制 exec 失败 / 端口超时" 这种
		// orchestrator 内部 return 出来的错都会被吞掉,用户只看到
		// devctl 静默退出,完全无从排查。
		fmt.Fprintf(color.Error, "\n%s %v\n", color.RedString("error:"), err)
		os.Exit(1)
	}
}
