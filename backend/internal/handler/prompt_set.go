package handler

import (
	"github.com/YunBright/ClearTrade/backend/internal/errs"
	"github.com/YunBright/ClearTrade/backend/internal/model"
	"github.com/YunBright/ClearTrade/backend/internal/service"
	"github.com/gin-gonic/gin"
)

// PromptSetHandler 商品图提示词集合 HTTP 入口
type PromptSetHandler struct{ svc *service.PromptSetService }

func NewPromptSetHandler(svc *service.PromptSetService) *PromptSetHandler {
	return &PromptSetHandler{svc: svc}
}

// List 列出（按 name 模糊）
func (h *PromptSetHandler) List(c *gin.Context) {
	items, total, err := h.svc.List(c.Request.Context(), buildListFilter(c))
	if err != nil {
		Fail(c, err)
		return
	}
	OKPage(c, items, total, 1, 20)
}

// Get 取一条
func (h *PromptSetHandler) Get(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		Fail(c, err)
		return
	}
	m, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, m)
}

// Create 新建
func (h *PromptSetHandler) Create(c *gin.Context) {
	var m model.PromptSet
	if err := c.ShouldBindJSON(&m); err != nil {
		Fail(c, errs.Wrap(errs.ErrInvalidInput.Code, "请求体无效", 400, err))
		return
	}
	if err := h.svc.Create(c.Request.Context(), &m); err != nil {
		Fail(c, err)
		return
	}
	OK(c, m)
}

// Update 更新
func (h *PromptSetHandler) Update(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		Fail(c, err)
		return
	}
	var m model.PromptSet
	if err := c.ShouldBindJSON(&m); err != nil {
		Fail(c, errs.Wrap(errs.ErrInvalidInput.Code, "请求体无效", 400, err))
		return
	}
	if err := h.svc.Update(c.Request.Context(), id, &m); err != nil {
		Fail(c, err)
		return
	}
	OK(c, m)
}

// Delete 软删
func (h *PromptSetHandler) Delete(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		Fail(c, err)
		return
	}
	if err := h.svc.SoftDelete(c.Request.Context(), id); err != nil {
		Fail(c, err)
		return
	}
	OK(c, gin.H{"id": id})
}
