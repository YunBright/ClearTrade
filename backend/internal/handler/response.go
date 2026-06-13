// Package handler HTTP handler 统一响应
package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/YunBright/ClearTrade/backend/internal/errs"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// Response 统一响应结构
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// PageData 列表分页响应
type PageData struct {
	Items interface{} `json:"items"`
	Total int64       `json:"total"`
	Page  int         `json:"page"`
	Size  int         `json:"size"`
}

// OK 成功响应
func OK(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{Code: 0, Message: "ok", Data: data})
}

// OKPage 分页成功
func OKPage(c *gin.Context, items interface{}, total int64, page, size int) {
	c.JSON(http.StatusOK, Response{Code: 0, Message: "ok", Data: PageData{
		Items: items, Total: total, Page: page, Size: size,
	}})
}

// Fail 业务错误
func Fail(c *gin.Context, err error) {
	if err == nil {
		c.JSON(http.StatusOK, Response{Code: 0, Message: "ok"})
		return
	}
	var apiErr *errs.APIError
	if errors.As(err, &apiErr) {
		c.JSON(apiErr.HTTPStatus, Response{Code: 1, Message: apiErr.Message})
		return
	}

	// 校验器错误
	var ves validator.ValidationErrors
	if errors.As(err, &ves) {
		msg := ves[0].Field() + " " + ves[0].Tag()
		c.JSON(http.StatusBadRequest, Response{Code: 1, Message: msg})
		return
	}

	// 兜底 500
	slog.Error("handler unhandled error", "err", err)
	c.JSON(http.StatusInternalServerError, Response{
		Code:    1,
		Message: "服务器内部错误",
	})
}
