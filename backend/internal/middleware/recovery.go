package middleware

import (
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/YunBright/ClearTrade/backend/internal/errs"
	"github.com/gin-gonic/gin"
)

// Recovery 捕获 panic，写日志并返回 500
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				slog.Error("panic recovered",
					"err", r,
					"path", c.Request.URL.Path,
					"stack", string(debug.Stack()),
				)
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"code":    errs.ErrInternal.Code,
					"message": "服务器内部错误",
				})
			}
		}()
		c.Next()
	}
}
