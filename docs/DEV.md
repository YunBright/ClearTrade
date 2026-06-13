# ClearTrade 本地开发环境

`devctl` 是为 ClearTrade 量身定制的本地一键开发编排工具。它用 Go 写成,
**Postgres + Redis 仍跑在 Docker 里**(数据持久化、零污染),**Backend 在本机原生运行**(Go `go build` + 启动二进制,保存即热重载),**Frontend 通过 `ng serve` 原生运行**(Angular 自带 HMR / watch)。整个环境被一条 PowerShell 命令拉起。

---

## 1. 一键启动

### 前置条件

| 工具 | 版本 | 用途 |
| --- | --- | --- |
| Docker Desktop | 最新 | 跑 postgres + redis |
| Go | ≥ 1.23 | 编译/运行 backend 和 devctl 本身 |
| Node.js | ≥ 20 | 运行 `ng serve` |
| PowerShell | 7+ (`pwsh`) | 一键启动脚本 |

### 启动

在仓库根目录(`ClearTrade/`)下,任意一种方式都可以:

```powershell
# 一键(推荐)
.\scripts\dev-up.ps1

# 等价
pwsh -File scripts\devctl.ps1 up
```

首次运行会自动:
1. 编译 `tools/devctl/bin/devctl.exe`(只做一次,大约 30~60s,下载 Go 依赖)
2. 复制 `proxy.conf.json` → `proxy.conf.local.json`,并把 `target` 改成本机 `localhost:8080`

启动成功后会看到:

```
  frontend  →  http://localhost:4200
  backend   →  http://localhost:8080/api/v1
  postgres  →  localhost:15432  (cleartrade / cleartrade)
  redis     →  localhost:16379
```

浏览器打开 <http://localhost:4200>,默认账号 `admin / admin123`。

> 工具不会自动打开浏览器 — 终端会停在这里,等待 Ctrl+C 关闭。

### 停止

按 **Ctrl+C** 即可优雅停机(后端进程、前端进程、postgres、redis 都会收到关闭信号)。
也可以在另一个终端运行 `devctl down` —— 默认保留数据,加 `--volumes` 才会连卷一起清掉:

```powershell
pwsh -File scripts\devctl.ps1 down            # 数据保留
pwsh -File scripts\devctl.ps1 down --volumes  # 全清,慎用
```

---

## 2. 日常命令

所有命令都以 `devctl <subcommand>` 形式调用(通过 `scripts\devctl.ps1` 转发到编译好的二进制):

| 命令 | 作用 |
| --- | --- |
| `devctl up` | 启动整个栈(blocking,Ctrl+C 退出) |
| `devctl down` | 停掉后端、前端、postgres、redis |
| `devctl down --volumes` | 同上,额外删掉 postgres / redis 数据卷 |
| `devctl status` | 看每个服务的 PID、端口、状态 |
| `devctl restart backend` | 重新编译 + 启动后端 |
| `devctl restart frontend` | 重启 `ng serve` |
| `devctl restart postgres` | `docker compose restart postgres` |
| `devctl open-logs` | 在文件资源管理器里打开 `logs/` |
| `devctl doctor` | 启动前的环境体检 |

### 启动前先体检

第一次装机、或者 docker 出了怪问题,先跑:

```powershell
pwsh -File scripts\devctl.ps1 doctor
```

期望看到所有检查都是 ✓:

```
  ✓ docker daemon              20.10.x
  ✓ go ≥ 1.23                  go version go1.23.x ...
  ✓ npm (Node) installed       10.x.x
  ✓ .env exists                C:\...\ClearTrade\.env
  ✓ port 8080 free (backend)   free
  ✓ port 4200 free (frontend)  free
  ✓ port 15432 free (postgres) free
  ✓ port 16379 free (redis)    free
```

---

## 3. 后端热重载

`devctl up` 启动时会监听 `backend/**/*.go`(`go.mod` / `go.sum` 也会)。

**保存即重建**:在 IDE 里改任意 Go 文件并保存,会在 ~500ms 后看到:

```
  ✓ backend rebuilt & restarted (pid=12345)
```

新 PID 会写进 `logs/devctl.log`。你**不需要**手动 `go build`,也**不需要**重启 devctl。

### 编译失败时的行为

故意改坏代码保存,例如:

```go
func main() {
    syntax error
}
```

`logs/backend.log` 会看到:

```
backend changed, rebuilding...
go build: ...
# github.com/YunBright/ClearTrade/backend/cmd/api
./main.go:7:1: syntax error: ...
```

**旧的 backend 进程会继续运行**(不打断你的旧版本会话),只有编译通过才会 swap。
改对之后再保存一次,即可热重载上去。

### 监听的范围

- `backend/cmd/**/*.go`、`backend/internal/**/*.go` —— 触发 rebuild
- `backend/go.mod`、`backend/go.sum` —— 触发 rebuild
- `backend/.env` —— 触发 rebuild(因为是后端启动时加载的)
- `backend/bin/`、`backend/.git/` —— 忽略

---

## 4. 日志查看

devctl 把所有服务输出写到 `logs/<service>.log` —— **无颜色、纯文本**,
方便 `grep` / IDE 跳转 / 复制粘贴。

### 实时跟踪

新开一个终端:

```powershell
# 跟踪后端
pwsh -File scripts\devctl.ps1 logs backend -f

# 跟踪前端
pwsh -File scripts\devctl.ps1 logs frontend -f

# 全部一起看(带 [BACKEND] [FRONTEND] 前缀)
pwsh -File scripts\devctl.ps1 logs all -f
```

### 过滤错误

Angular 编译错误、TS 错误通常是大段的 `ERROR` 块,只看错误行:

```powershell
pwsh -File scripts\devctl.ps1 logs frontend --filter "ERROR"

# 后端 panic
pwsh -File scripts\devctl.ps1 logs backend --filter "panic"

# 数据库错误
pwsh -File scripts\devctl.ps1 logs postgres --filter "ERROR"
```

`--filter` 是大小写不敏感的子串匹配。

### 直接打开文件

如果你更喜欢用编辑器或 IDE 打开:

```powershell
pwsh -File scripts\devctl.ps1 open-logs
```

或者手动 `code C:\...\ClearTrade\logs\backend.log`。

### 各服务日志说明

| 文件 | 内容 | 提示 |
| --- | --- | --- |
| `logs/backend.log` | Gin 服务 stdout/stderr(slog JSON 输出) | 默认 JSON 格式,适合 `jq` |
| `logs/frontend.log` | `ng serve` 完整输出 | 看 `ERROR` / `WARN` 行 |
| `logs/postgres.log` | postgres 启动 + 查询 | `connection received` 是正常的 |
| `logs/redis.log` | redis 启动 + 命令 | 默认 INFO 级别 |
| `logs/devctl.log` | devctl 自己的事件(rebuild 触发、PID、退出码) | 看 rebuild 是否成功 |

> ⚠️ 每次 `devctl up` 都会**清空** `backend.log` / `frontend.log`(便于定位最新问题)。postgres / redis 用追加模式,需要保留历史请勿删除 `pgdata` 卷。

---

## 5. 常见问题排查

### 5.1 端口被占用

**症状**:`devctl up` 一上来就报:

```
port 8080 (backend) is already in use — run `devctl down` or free the port
```

**处理**:
1. 找占用者:`netstat -ano | findstr :8080`(PowerShell 里)
2. 看是另一个 devctl 残留还是别的程序
3. `devctl down` 之后再 up;或者直接 `taskkill /F /PID <pid>`

### 5.2 Docker 起不来

**症状**:`docker compose up` 失败,或 `doctor` 报 `docker daemon` ✗。

**处理**:
1. 看 Docker Desktop 是否在运行(系统托盘图标)
2. `docker ps` 看 daemon 是否能列出容器
3. 看 `logs/postgres.log`(如果起过)
4. `docker compose logs postgres` 看 docker 自己的视图

### 5.3 后端编译失败

**症状**:`logs/backend.log` 出现 `go build: ...` 红色错误堆。

**处理**:
1. 直接编辑 IDE 里的文件,IDE 会同时报错
2. 也可在 `backend/` 目录下手动 `go build ./cmd/api` 看完整错误
3. 编译失败的源码不影响旧后端运行(它继续用上一份成功构建的二进制)

### 5.4 前端 npm install 失败

**症状**:`logs/frontend.log` 出现 `npm ERR!`。

**处理**:
```powershell
# 1. 停掉 devctl
pwsh -File scripts\devctl.ps1 down

# 2. 清空 node_modules + 锁文件
Remove-Item -Recurse -Force frontend\tradewind\node_modules
Remove-Item frontend\tradewind\package-lock.json -ErrorAction SilentlyContinue

# 3. 再起
.\scripts\dev-up.ps1
```

### 5.5 前端编译错误

**症状**:`logs/frontend.log` 一片 `ERROR in ./src/...`,但 `http://localhost:4200` 仍然能开(只是有红色错误覆盖层)。

**处理**:
1. 浏览器里看 Vite/Angular 报错位置
2. `devctl logs frontend --filter "ERROR"` 拿到完整堆栈
3. IDE 里改正,保存 → `ng serve` 自动 HMR,不需要 devctl 介入

### 5.6 改了 .env 没生效

devctl 启动后端时把 `.env` 加载到进程 env。后端进程是常驻的,改 `.env` 后:

```powershell
pwsh -File scripts\devctl.ps1 restart backend
```

`watcher.go` 已经把 `.env` 视为 trigger 文件,但**不会自动重启**后端 —— 需要你显式 `restart`(避免误改 .env 打断服务)。

### 5.7 改了 `proxy.conf.json` 不生效

devctl 在每次 `up` 启动时**只读** `proxy.conf.json` 一次,生成 `proxy.conf.local.json` 给 Angular 用。

如果改 `proxy.conf.json`:
```powershell
pwsh -File scripts\devctl.ps1 restart frontend
```

### 5.8 数据库连接被拒

**症状**:浏览器登录页能开,但提交登录后 `logs/backend.log` 出现
`failed to connect to ...:15432: dial tcp 127.0.0.1:15432: connectex: ...`。

**处理**:
1. `devctl status` —— 看 postgres 是不是 `up/healthy`
2. 如果是 `stopped`,`devctl up` 重启(它会自动 `docker compose up -d postgres redis`)
3. 如果 `up/healthy` 但仍然连不上,看 `logs/postgres.log` 是否在重启循环
4. 最坏情况:`devctl down --volumes && devctl up`(注意:数据会丢)

### 5.9 Ctrl+C 没停干净

**症状**:按 Ctrl+C 后终端退出,但 `tasklist` 里还能看到 devctl.exe。

**处理**:再开一个终端 `devctl down` 兜底。

---

## 6. 与 `docker-compose.yml` 的关系

devctl **不替代** `docker-compose.yml`,而是在它之上加一层:

- `docker-compose.yml` 里的 `postgres` / `redis` 服务:devctl 通过 `docker compose` CLI 调用,**配置不动**
- `backend` 服务:devctl **跳过**(不通过 compose 启动),改成在主机上原生 `go run` —— 获得热重载
- `frontend` 服务:devctl **跳过**,改成在主机上原生 `npm start` —— dev 体验与 `ng serve` 一致

如果你需要完整的纯容器化(不热重载),老办法照旧:

```powershell
docker compose up -d
```

---

## 7. 文件位置速查

| 路径 | 内容 |
| --- | --- |
| `tools/devctl/` | devctl 源码(Go module) |
| `tools/devctl/bin/devctl.exe` | 编译产物(`scripts/devctl.ps1` 自动构建) |
| `scripts/devctl.ps1` | devctl 通用入口(转发任意参数) |
| `scripts/dev-up.ps1` | 一键启动快捷方式 |
| `logs/` | 所有服务日志(gitignored) |
| `.devctl/state.json` | 运行时 PID/端口状态(gitignored) |
| `backend/bin/api.exe` | devctl 编译的后端二进制(gitignored) |
| `frontend/tradewind/proxy.conf.local.json` | devctl 生成的本地代理配置(gitignored) |
| `frontend/tradewind/node_modules/` | Angular 依赖(gitignored) |
