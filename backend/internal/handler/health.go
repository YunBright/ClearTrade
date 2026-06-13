package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"github.com/redis/go-redis/v9"
)

// HealthHandler 健康检查
type HealthHandler struct {
	db    *gorm.DB
	rdb   *redis.Client
}

// NewHealthHandler
func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

// SetDeps 注入依赖（避免循环引用）
func (h *HealthHandler) SetDeps(db *gorm.DB, rdb *redis.Client) {
	h.db = db
	h.rdb = rdb
}

// Healthz liveness probe
func (h *HealthHandler) Healthz(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// Readyz readiness probe
func (h *HealthHandler) Readyz(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	result := gin.H{"db": "ok", "redis": "ok"}
	status := http.StatusOK

	if h.db != nil {
		sqlDB, err := h.db.DB()
		if err != nil || sqlDB.PingContext(ctx) != nil {
			result["db"] = "down"
			status = http.StatusServiceUnavailable
		}
	}
	if h.rdb != nil {
		if err := h.rdb.Ping(ctx).Err(); err != nil {
			result["redis"] = "down"
			status = http.StatusServiceUnavailable
		}
	}
	c.JSON(status, result)
}
