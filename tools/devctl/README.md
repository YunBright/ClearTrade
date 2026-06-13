# devctl

Local development orchestrator for ClearTrade. One Go binary that:

- starts Postgres + Redis via `docker compose`
- runs the Go backend natively with `fsnotify` hot-reload on file save
- runs the Angular frontend via `ng serve`
- exposes a single log view (`devctl logs <service>`)
- provides preflight checks (`devctl doctor`)

## Subcommands

| Command | What it does |
| --- | --- |
| `devctl up` | Bring up the whole stack (blocks; Ctrl+C to stop) |
| `devctl down` | Stop everything (data preserved; `--volumes` to drop) |
| `devctl status` | Show running services, PIDs, ports |
| `devctl logs <svc> [-f] [--filter <substr>]` | Tail a service's log |
| `devctl restart <svc>` | Rebuild + restart one service |
| `devctl open-logs` | Open the logs/ directory in a file explorer |
| `devctl doctor` | Preflight checks (docker, go, node, .env, ports) |

## Build

```powershell
cd tools/devctl
go build -o bin/devctl.exe .
```

Or just call the PowerShell wrapper — it builds on first run:

```powershell
..\..\scripts\dev-up.ps1
```

## Project layout

```
tools/devctl/
├── main.go                 # entry point
├── internal/
│   ├── cmd/                # cobra subcommands
│   ├── orchestrator/       # docker/backend/frontend/watcher/state
│   ├── logs/               # log file store + tailer
│   ├── config/             # resolved runtime config
│   └── ui/                 # banner / spinner / colour
└── bin/                    # devctl.exe (gitignored)
```

See [../../docs/DEV.md](../../docs/DEV.md) for the full local-dev guide.
