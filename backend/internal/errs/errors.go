// Package errs 统一业务错误码
package errs

import (
	"errors"
	"net/http"
)

// APIError 业务错误，所有 handler 统一返回该结构
type APIError struct {
	Code       string `json:"code"`                  // 业务错误码
	Message    string `json:"message"`               // 用户可读消息（中文）
	HTTPStatus int    `json:"-"`                     // HTTP 状态码
	Internal   error  `json:"-"`                     // 内部错误（不打 JSON）
}

func (e *APIError) Error() string {
	if e.Internal != nil {
		return e.Message + ": " + e.Internal.Error()
	}
	return e.Message
}

func (e *APIError) Unwrap() error { return e.Internal }

// 构造
func New(code, message string, status int) *APIError {
	return &APIError{Code: code, Message: message, HTTPStatus: status}
}

func Wrap(code, message string, status int, err error) *APIError {
	return &APIError{Code: code, Message: message, HTTPStatus: status, Internal: err}
}

// 常用错误
var (
	ErrNotFound        = New("NOT_FOUND", "资源不存在", http.StatusNotFound)
	ErrConflict        = New("CONFLICT", "数据冲突", http.StatusConflict)
	ErrInvalidInput    = New("INVALID_INPUT", "参数无效", http.StatusBadRequest)
	ErrUnauthorized    = New("UNAUTHORIZED", "未登录或登录已过期", http.StatusUnauthorized)
	ErrForbidden       = New("FORBIDDEN", "无权限", http.StatusForbidden)
	ErrInternal        = New("INTERNAL", "服务器内部错误", http.StatusInternalServerError)
	ErrInsufficient    = New("INSUFFICIENT_STOCK", "库存不足", http.StatusUnprocessableEntity)
	ErrPeriodClosed    = New("PERIOD_CLOSED", "会计期间已关闭", http.StatusUnprocessableEntity)
	ErrCreditExceeded  = New("CREDIT_EXCEEDED", "客户信用额度超额", http.StatusUnprocessableEntity)
	ErrAlreadyPosted   = New("ALREADY_POSTED", "单据已过账", http.StatusUnprocessableEntity)
	ErrAlreadyVoided   = New("ALREADY_VOIDED", "单据已作废", http.StatusUnprocessableEntity)
	ErrInvalidDiscount = New("INVALID_DISCOUNT", "折扣率必须在 0-100 之间", http.StatusBadRequest)
)

// As 判断 err 是否是 APIError
func As(err error) (*APIError, bool) {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr, true
	}
	return nil, false
}
