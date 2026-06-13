# ClearTrade Backend Makefile
# 容器外使用：仅在本地安装了 Go 时有效
# 推荐：所有开发/构建都通过 docker compose

GO            ?= go
BINARY_NAME   ?= api
MIGRATIONS    ?= ./migrations
DOCKER_IMAGE  ?= cleartrade-backend

.PHONY: help build run test tidy clean docker-build docker-run migrate-up migrate-down

help: ## 显示帮助
	@echo "ClearTrade 后端 Makefile"
	@echo ""
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

build: ## 编译二进制
	$(GO) build -o bin/$(BINARY_NAME) ./cmd/api

run: ## 本地运行（需要本地有 Go + PostgreSQL + Redis）
	$(GO) run ./cmd/api

test: ## 运行测试
	$(GO) test ./... -v

tidy: ## go mod tidy
	$(GO) mod tidy

clean: ## 清理构建产物
	rm -rf bin/ dist/

docker-build: ## 构建后端 Docker 镜像
	docker build -t $(DOCKER_IMAGE) .

docker-run: ## 启动整个 docker compose 栈（推荐）
	cd .. && docker compose up -d

migrate-up: ## 手动跑迁移（容器内）
	docker compose exec backend /app/api

migrate-down: ## 回滚迁移（危险！）
	migrate -path $(MIGRATIONS) -database "$${DB_MIGRATION_URL}" down 1
