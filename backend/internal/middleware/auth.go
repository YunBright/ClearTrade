// Package middleware 统一 HTTP 中间件
package middleware

import (
	"strings"

	"github.com/YunBright/ClearTrade/backend/internal/auth"
	"github.com/YunBright/ClearTrade/backend/internal/errs"
	"github.com/gin-gonic/gin"
)

const (
	CtxKeyUserID     = "userID"
	CtxKeyEmployeeID = "employeeID"
	CtxKeyUsername   = "username"
	CtxKeyRole       = "role"
)

// Auth 校验 Authorization: Bearer <token>，把 claims 塞到 ctx
func Auth(jwtMgr *auth.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.GetHeader("Authorization")
		if h == "" {
			respondUnauthorized(c, "未提供认证信息")
			return
		}
		parts := strings.SplitN(h, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			respondUnauthorized(c, "认证格式错误")
			return
		}
		claims, err := jwtMgr.Parse(parts[1])
		if err != nil {
			respondUnauthorized(c, "登录已过期或无效")
			return
		}
		c.Set(CtxKeyUserID, claims.UserID)
		c.Set(CtxKeyEmployeeID, claims.EmployeeID)
		c.Set(CtxKeyUsername, claims.Username)
		c.Set(CtxKeyRole, claims.Role)
		c.Next()
	}
}

func respondUnauthorized(c *gin.Context, msg string) {
	c.AbortWithStatusJSON(errs.ErrUnauthorized.HTTPStatus, gin.H{
		"code":    errs.ErrUnauthorized.Code,
		"message": msg,
	})
}

// GetUserID 从 ctx 取 user id
func GetUserID(c *gin.Context) int64 {
	v, _ := c.Get(CtxKeyUserID)
	if id, ok := v.(int64); ok {
		return id
	}
	return 0
}

// GetEmployeeID 从 ctx 取 employee id
func GetEmployeeID(c *gin.Context) int64 {
	v, _ := c.Get(CtxKeyEmployeeID)
	if id, ok := v.(int64); ok {
		return id
	}
	return 0
}

// GetRole 从 ctx 取 role
func GetRole(c *gin.Context) string {
	v, _ := c.Get(CtxKeyRole)
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
