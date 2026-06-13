// Package service - 认证服务
package service

import (
	"context"
	"errors"
	"time"

	"github.com/YunBright/ClearTrade/backend/internal/auth"
	"github.com/YunBright/ClearTrade/backend/internal/errs"
	"github.com/YunBright/ClearTrade/backend/internal/model"
	"github.com/YunBright/ClearTrade/backend/internal/repository"
	"gorm.io/gorm"
)

// AuthService 认证
type AuthService struct {
	db    *gorm.DB
	repos *repository.Registry
	jwt   *auth.Manager
}

// AuthedUser 登录成功返回的用户信息
type AuthedUser struct {
	UserID     int64
	Username   string
	Role       string
	Name       string
	EmployeeID int64
}

func NewAuthService(db *gorm.DB, repos *repository.Registry, jwt *auth.Manager) *AuthService {
	return &AuthService{db: db, repos: repos, jwt: jwt}
}

// Login 校验用户名/密码并签发 JWT
func (s *AuthService) Login(ctx context.Context, username, password string) (string, time.Time, *AuthedUser, error) {
	var usr model.SysUser
	if err := s.db.WithContext(ctx).Where("username = ?", username).First(&usr).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", time.Time{}, nil, errs.ErrUnauthorized
		}
		return "", time.Time{}, nil, errs.Wrap(errs.ErrInternal.Code, "查询用户失败", 500, err)
	}
	if !usr.Enabled {
		return "", time.Time{}, nil, errs.New("DISABLED", "账号已停用", 403)
	}
	if !auth.VerifyPassword(usr.PasswordHash, password) {
		return "", time.Time{}, nil, errs.ErrUnauthorized
	}

	var emp model.Employee
	empName := ""
	if err := s.db.WithContext(ctx).Where("id = ?", usr.EmployeeID).First(&emp).Error; err == nil {
		empName = emp.Name
	}

	tok, exp, err := s.jwt.Issue(usr.ID, usr.EmployeeID, usr.Username, usr.Role)
	if err != nil {
		return "", time.Time{}, nil, errs.Wrap(errs.ErrInternal.Code, "签发 token 失败", 500, err)
	}
	_ = s.db.WithContext(ctx).Model(&usr).Update("last_login_at", time.Now())
	return tok, exp, &AuthedUser{
		UserID:     usr.ID,
		Username:   usr.Username,
		Role:       usr.Role,
		Name:       empName,
		EmployeeID: usr.EmployeeID,
	}, nil
}
