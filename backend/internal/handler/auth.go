package handler

import (
	"github.com/YunBright/ClearTrade/backend/internal/errs"
	"github.com/YunBright/ClearTrade/backend/internal/service"
	"github.com/gin-gonic/gin"
)

// AuthHandler 认证相关
type AuthHandler struct {
	svc *service.AuthService
}

func NewAuthHandler(svc *service.AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

type loginReq struct {
	Username string `json:"username" binding:"required" example:"admin"`
	Password string `json:"password" binding:"required" example:"admin123"`
}

type loginResp struct {
	Token     string `json:"token"`
	ExpiresAt string `json:"expires_at"`
	UserID    int64  `json:"user_id"`
	Username  string `json:"username"`
	Role      string `json:"role"`
	Name      string `json:"name"`
}

// Login 登录
// @Summary 登录
// @Tags auth
// @Accept json
// @Produce json
// @Param body body loginReq true "登录信息"
// @Success 200 {object} Response
// @Router /api/v1/auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, errs.Wrap(errs.ErrInvalidInput.Code, errs.ErrInvalidInput.Message, 400, err))
		return
	}
	tok, exp, u, err := h.svc.Login(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, loginResp{
		Token:     tok,
		ExpiresAt: exp.UTC().Format("2006-01-02T15:04:05Z07:00"),
		UserID:    u.UserID,
		Username:  u.Username,
		Role:      u.Role,
		Name:      u.Name,
	})
}

// Logout 登出（前端清掉 token 即可；这里仅占位）
func (h *AuthHandler) Logout(c *gin.Context) {
	OK(c, gin.H{"message": "ok"})
}

// Me 当前用户
func (h *AuthHandler) Me(c *gin.Context) {
	uid, _ := c.Get("userID")
	username, _ := c.Get("username")
	role, _ := c.Get("role")
	OK(c, gin.H{
		"user_id":  uid,
		"username": username,
		"role":     role,
	})
}
