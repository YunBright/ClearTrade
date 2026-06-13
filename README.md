# ClearTrade

速达 3000 Pro V8.53 进销存 ERP 的现代化重写版。
后端 Go (Gin + GORM) + PostgreSQL + Redis，前端 Angular 22 + ng-zorro-antd。

> 设计依据：[snap/速达3000-PostgreSQL数据库设计.md](snap/速达3000-PostgreSQL数据库设计.md)

## 快速开始

### 前置条件

- [Docker Desktop](https://www.docker.com/products/docker-desktop/)（含 docker compose v2）
- 可选：[Git for Windows](https://git-scm.com/download/win)

### 一键启动

```powershell
# 1. 复制环境配置
cp .env.example .env

# 2. 启动所有服务（首次会拉镜像、编译后端、装前端依赖，约 5-10 分钟）
docker compose up -d

# 3. 查看日志
docker compose logs -f backend

# 4. 访问
# 前端：http://localhost:4200
# 后端健康检查：http://localhost:8080/api/v1/healthz
# PostgreSQL：localhost:5432（cleartrade/cleartrade）
# Redis：localhost:6379

# 默认账户：admin / admin123
```

### 常用命令

```powershell
docker compose ps                  # 查看服务状态
docker compose restart backend     # 重启后端
docker compose down                # 停止并移除容器
docker compose down -v             # 同时清空数据卷（慎用）
docker compose logs --tail=100 backend    # 后端最近 100 行日志
```

### 开发模式

后端热重载：使用 `devctl up` 启动后,编辑 `backend/` 下任意 `.go` 文件并保存,devctl 会自动 `go build` + 重启后端(秒级反馈)。编译失败时旧进程保持运行,新代码不会打断你。

前端热重载：编辑 `frontend/tradewind/src/` 下的文件,Angular dev server 自动 HMR,不需要 devctl 介入。

数据库迁移:编辑 `backend/migrations/*.sql` 后 `devctl restart backend`,golang-migrate 自动检测并应用新版本。

> 完整排错指引、更多命令、`logs/` 文件分布:见 [docs/DEV.md](docs/DEV.md)。

## 本地开发环境 (推荐)

`devctl` 是一个 Go 编写的本地开发编排器,Postgres + Redis 走 Docker,后端走 `go build` + 原生运行(保存即热重载),前端走 `ng serve`。比纯 `docker compose` 启动快、调试更直接。

```powershell
# 第一次:复制 .env
cp .env.example .env

# 启动(首次会编译 devctl,30~60s)
.\scripts\dev-up.ps1

# 浏览器:http://localhost:4200  默认账户 admin / admin123
```

详细命令、日志查看、错误排查:见 [docs/DEV.md](docs/DEV.md)。

简版常用命令:

```powershell
pwsh -File scripts\devctl.ps1 doctor         # 启动前自检
pwsh -File scripts\devctl.ps1 status         # 看运行状态
pwsh -File scripts\devctl.ps1 logs backend -f             # 跟踪后端日志
pwsh -File scripts\devctl.ps1 logs frontend --filter ERROR # 只看前端错误
pwsh -File scripts\devctl.ps1 restart backend             # 强制 rebuild + restart
pwsh -File scripts\devctl.ps1 down                         # 停掉整个栈
```

> 想用纯容器化(无热重载)依然可以:`docker compose up -d` 老办法照旧。

## 项目结构

```
ClearTrade/
├── docker-compose.yml          # 容器化启动(也可由 devctl 调用)
├── docs/DEV.md                 # 本地开发指南 (devctl / 日志 / 排错)
├── scripts/                    # PowerShell 一键启动
│   ├── devctl.ps1
│   └── dev-up.ps1
├── tools/devctl/               # devctl 源码(Go module)
├── logs/                       # devctl 写的服务日志(gitignored)
├── .env.example                # 环境变量模板
├── snap/                       # 设计文档
├── backend/                    # Go 后端
│   ├── cmd/api/main.go
│   ├── internal/
│   │   ├── config/             # viper 配置加载
│   │   ├── db/                 # postgres + redis + migrate
│   │   ├── auth/               # JWT + bcrypt
│   │   ├── middleware/         # auth, recovery, cors, request_id, logger
│   │   ├── errs/               # 统一错误码
│   │   ├── numrule/            # 单据号原子分配
│   │   ├── model/              # GORM 实体
│   │   ├── dto/                # 请求/响应
│   │   ├── repository/         # 数据访问
│   │   ├── service/            # 业务逻辑
│   │   ├── handler/            # HTTP handler
│   │   └── router/             # 路由注册
│   └── migrations/             # SQL 迁移文件
└── frontend/tradewind/         # Angular 22 前端
    └── src/app/
        ├── core/               # 鉴权、HTTP、工具
        ├── shared/             # 通用组件、管道
        ├── layout/             # 布局壳
        └── features/           # 业务模块
            ├── basic-data/     # 基础资料（10 个）
            ├── docs/           # 单据引擎（5 种类型）
            ├── payment/        # 收付款
            ├── ledger/         # 应收应付
            ├── reports/        # 报表
            └── dashboard/      # 仪表盘
```

## 默认数据（seed）

启动时自动写入：

- **单位** 10 个（件、包、箱、瓶、斤、盒、提、扎、袋、个）
- **仓库** 2 个（梨山仓默认、主仓）
- **资金账户** 2 个（现金、基本户）
- **会计期间** 当前月
- **单据编号规则** 7 条（XK 销货 / XT 销退 / CS 采购 / CT 采购退 / SK 收款 / FK 付款）
- **管理员** `admin / admin123`

## API 约定

- Base path: `/api/v1`
- 鉴权：除 `POST /auth/login` 外均需 `Authorization: Bearer <jwt>`
- 统一响应：`{ "code": 0, "message": "ok", "data": ... }`
- 错误码：非 0 表示业务错误，HTTP 状态码在 400/401/403/404/409/422/500 中
- 分页：请求 `?page=1&size=20`，响应 `{ "items": [...], "total": 123, "page": 1, "size": 20 }`

## 关键业务规则

1. **金额**：全程 `NUMERIC(18,4)` / `decimal.Decimal`，禁止 `float64`
2. **库存**：不允许负库存（除非开启 `ALLOW_NEGATIVE_STOCK` 选项）
3. **成本**：移动加权平均法（采购入库时重算）
4. **批号**：批号管理商品出库走 FIFO
5. **信用**：SO 触发 `credit_limit` 校验，`BLOCK_CREDIT_EXCEED` 控制阻塞
6. **期间**：所有单据必须落在当前未结账期间内
7. **过账不可逆**：POSTED 状态单据不能改、不能删，只能红冲

## v1 不包含的功能

- 用户管理 / RBAC（仅 admin 账户）
- i18n（中文硬编码）
- 审计日志表（依赖 created_by/updated_by 字段）
- 多公司 / 多租户
- 调拨单、序列号、批次合并、多币种
- 期间结转 UI（保留 `is_closed` 标志和守卫）
- 物化视图、定时任务
- e2e 测试（仅 Go unit + Angular Vitest）
- CI/CD、K8s 清单

## 许可证

Apache 2.0 — 详见 [LICENSE](LICENSE)
