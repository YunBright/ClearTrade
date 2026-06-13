package service

import (
	"github.com/YunBright/ClearTrade/backend/internal/auth"
	"github.com/shopspring/decimal"
)

// hashPassword 包内调用的密码 hash 工具
func hashPassword(plain string) (string, error) {
	return auth.HashPassword(plain)
}

// decimalOne 复用常量
func decimalOne() decimal.Decimal { return decimal.NewFromInt(1) }
