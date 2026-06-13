// Package main 启动 ClearTrade API 服务
//
// 启动序列：load config → init logger → open db → open redis → run migrations → register routes → http.Server
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/YunBright/ClearTrade/backend/internal/auth"
	"github.com/YunBright/ClearTrade/backend/internal/config"
	"github.com/YunBright/ClearTrade/backend/internal/db"
	"github.com/YunBright/ClearTrade/backend/internal/errs"
	"github.com/YunBright/ClearTrade/backend/internal/handler"
	"github.com/YunBright/ClearTrade/backend/internal/logger"
	"github.com/YunBright/ClearTrade/backend/internal/middleware"
	"github.com/YunBright/ClearTrade/backend/internal/repository"
	"github.com/YunBright/ClearTrade/backend/internal/router"
	"github.com/YunBright/ClearTrade/backend/internal/service"
)

func main() {
	// 1. 加载配置
	cfg, err := config.Load()
	if err != nil {
		panic("加载配置失败: " + err.Error())
	}

	// 2. 初始化日志
	logger.Init(cfg.Log.Level, cfg.Log.Encoding)
	slog.Info("ClearTrade 启动", "env", cfg.App.Env, "name", cfg.App.Name)

	// 3. 打开 PostgreSQL
	gormDB, err := db.OpenPostgres(cfg.DB)
	if err != nil {
		slog.Error("打开 PostgreSQL 失败", "err", err)
		os.Exit(1)
	}
	sqlDB, _ := gormDB.DB()
	defer func() { _ = sqlDB.Close() }()

	// 4. 运行迁移
	if err := db.RunMigrations(cfg.DB, "migrations"); err != nil {
		slog.Error("数据库迁移失败", "err", err)
		os.Exit(1)
	}
	slog.Info("数据库迁移完成")

	// 5. 打开 Redis
	rdb, err := db.OpenRedis(cfg.Redis)
	if err != nil {
		slog.Error("打开 Redis 失败", "err", err)
		os.Exit(1)
	}
	defer func() { _ = rdb.Close() }()

	// 6. 初始化 JWT
	jwtMgr := auth.NewManager(cfg.JWT.Secret, cfg.JWT.Issuer, time.Duration(cfg.JWT.TTLHours)*time.Hour)

	// 7. 注入依赖（仓储 → 服务 → handler）
	repos := repository.NewRegistry(gormDB)
	services := service.NewRegistry(gormDB, repos, jwtMgr)
	handlers := handler.New(services, jwtMgr)

	// 8. 注入健康检查依赖
	router.AttachDeps(handlers.Health, gormDB, rdb)

	// 9. 注册路由
	engine := router.New(cfg, handlers, jwtMgr)

	// 10. 启动 HTTP 服务（带优雅关闭）
	srv := &http.Server{
		Addr:         cfg.Server.Addr,
		Handler:      engine,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	// 启动
	go func() {
		slog.Info("HTTP 服务开始监听", "addr", cfg.Server.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("HTTP 服务异常退出", "err", err)
			os.Exit(1)
		}
	}()

	// 等待信号
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh
	slog.Info("收到关闭信号，开始优雅退出")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("优雅关闭失败", "err", err)
	}

	// 防止未使用
	_ = errs.ErrNotFound
	_ = middleware.Recovery()
	_ = handler.New
}
