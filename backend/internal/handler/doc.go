package handler

import (
	"strconv"
	"time"

	"github.com/YunBright/ClearTrade/backend/internal/errs"
	"github.com/YunBright/ClearTrade/backend/internal/middleware"
	"github.com/YunBright/ClearTrade/backend/internal/repository"
	"github.com/YunBright/ClearTrade/backend/internal/service"
	"github.com/gin-gonic/gin"
)

// DocHandler 单据 handler
type DocHandler struct{ svc *service.DocService }

func NewDocHandler(svc *service.DocService) *DocHandler { return &DocHandler{svc: svc} }

// List 单据列表
func (h *DocHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	f := repository.DocFilter{
		DocType: c.Query("type"),
		Status:  c.Query("status"),
		Keyword: c.Query("q"),
		Page:    page, Size: size,
	}
	if partyID, err := strconv.ParseInt(c.Query("party_id"), 10, 64); err == nil {
		f.PartyID = &partyID
	}
	if from := c.Query("from"); from != "" {
		if t, err := time.Parse("2006-01-02", from); err == nil {
			f.From = &t
		}
	}
	if to := c.Query("to"); to != "" {
		if t, err := time.Parse("2006-01-02", to); err == nil {
			f.To = &t
		}
	}
	items, total, err := h.svc.List(c.Request.Context(), f)
	if err != nil {
		Fail(c, err)
		return
	}
	OKPage(c, items, total, page, size)
}

// Options 单据下拉（按 type 过滤）
func (h *DocHandler) Options(c *gin.Context) {
	ds, err := h.svc.Options(c.Request.Context(), c.Query("type"))
	if err != nil {
		Fail(c, err)
		return
	}
	out := make([]gin.H, 0, len(ds))
	for _, d := range ds {
		out = append(out, gin.H{"id": d.ID, "doc_no": d.DocNo, "party_name": d.PartyName, "biz_date": d.BizDate})
	}
	OK(c, out)
}

// ListByParty 某往来单位的所有单据
func (h *DocHandler) ListByParty(c *gin.Context) {
	partyType := c.Param("partyType")
	partyID, err := strconv.ParseInt(c.Param("partyId"), 10, 64)
	if err != nil {
		Fail(c, errs.New("INVALID_INPUT", "无效的 partyId", 400))
		return
	}
	ds, err := h.svc.ListByParty(c.Request.Context(), partyType, partyID)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, ds)
}

// Get 详情
func (h *DocHandler) Get(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		Fail(c, err)
		return
	}
	hdr, lines, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, gin.H{"header": hdr, "lines": lines})
}

// Create 创建并过账
func (h *DocHandler) Create(c *gin.Context) {
	var req service.CreateDocReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, errs.Wrap(errs.ErrInvalidInput.Code, "请求体无效", 400, err))
		return
	}
	operatorID := middleware.GetEmployeeID(c)
	hdr, lines, err := h.svc.CreateAndPost(c.Request.Context(), req, operatorID)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, gin.H{"header": hdr, "lines": lines})
}

// Post 已保存的 DRAFT 过账
func (h *DocHandler) Post(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		Fail(c, err)
		return
	}
	if err := h.svc.Post(c.Request.Context(), id); err != nil {
		Fail(c, err)
		return
	}
	OK(c, gin.H{"id": id, "status": "POSTED"})
}

// Void 作废
func (h *DocHandler) Void(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		Fail(c, err)
		return
	}
	if err := h.svc.Void(c.Request.Context(), id); err != nil {
		Fail(c, err)
		return
	}
	OK(c, gin.H{"id": id, "status": "VOID"})
}
