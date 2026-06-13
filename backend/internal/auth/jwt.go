// Package auth JWT + 密码 hash 工具
package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Manager JWT 签发与解析
type Manager struct {
	secret []byte
	issuer string
	ttl    time.Duration
}

// NewManager 构造 Manager
func NewManager(secret, issuer string, ttl time.Duration) *Manager {
	if issuer == "" {
		issuer = "cleartrade"
	}
	return &Manager{secret: []byte(secret), issuer: issuer, ttl: ttl}
}

// Claims 自定义 JWT 载荷
type Claims struct {
	UserID     int64  `json:"uid"`
	EmployeeID int64  `json:"eid"`
	Username   string `json:"sub"`
	Role       string `json:"role"`
	jwt.RegisteredClaims
}

// Issue 签发 Token
func (m *Manager) Issue(userID, employeeID int64, username, role string) (string, time.Time, error) {
	now := time.Now()
	exp := now.Add(m.ttl)
	claims := Claims{
		UserID:     userID,
		EmployeeID: employeeID,
		Username:   username,
		Role:       role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.issuer,
			Subject:   username,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
			NotBefore: jwt.NewNumericDate(now),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, err := tok.SignedString(m.secret)
	return s, exp, err
}

// Parse 解析并校验 Token
func (m *Manager) Parse(tokenStr string) (*Claims, error) {
	claims := &Claims{}
	tok, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("非预期的签名算法")
		}
		return m.secret, nil
	}, jwt.WithIssuer(m.issuer))
	if err != nil {
		return nil, err
	}
	if !tok.Valid {
		return nil, errors.New("token 无效")
	}
	return claims, nil
}

// TTL 暴露给外部读取
func (m *Manager) TTL() time.Duration { return m.ttl }
