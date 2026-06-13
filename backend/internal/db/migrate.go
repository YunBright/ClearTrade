package db

import (
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/YunBright/ClearTrade/backend/internal/config"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

// RunMigrations 在启动时运行所有 up 迁移
// path 指向包含 000001_xxx.up.sql 的目录（相对于工作目录或绝对路径）
//
// 实现细节:使用 iofs source 配合 os.DirFS,而不是经典 file:// source。
// 后者在 Windows 上对带盘符的绝对路径有已知 bug
// (https://github.com/golang-migrate/migrate/issues/411),会错误地把
// 路径解析成 "." 导致 open 失败。iofs source 在所有平台上都正常工作。
func RunMigrations(cfg config.DBConfig, path string) error {
	fsys := os.DirFS(path)
	src, err := iofs.New(fsys, ".")
	if err != nil {
		return fmt.Errorf("init migrate source: %w", err)
	}
	defer src.Close()

	m, err := migrate.NewWithSourceInstance("iofs", src, cfg.MigrationURL())
	if err != nil {
		return fmt.Errorf("init migrate: %w", err)
	}
	defer func() {
		serr, derr := m.Close()
		if serr != nil {
			slog.Warn("migrate close source", "err", serr)
		}
		if derr != nil {
			slog.Warn("migrate close db", "err", derr)
		}
	}()

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("migrate up: %w", err)
	}
	return nil
}
