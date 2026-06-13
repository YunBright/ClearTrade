package handler

import (
	"strconv"
	"time"

	"github.com/YunBright/ClearTrade/backend/internal/repository"
	"github.com/YunBright/ClearTrade/backend/internal/service"
	"github.com/gin-gonic/gin"
)

// LedgerHandler 应收/应付台账读取
type LedgerHandler struct {
	receiptSvc *service.ReceiptService
	paymentSvc *service.PaymentService
	repos      *repository.Registry
}

func NewLedgerHandler(rs *service.ReceiptService, ps *service.PaymentService, repos *repository.Registry) *LedgerHandler {
	return &LedgerHandler{receiptSvc: rs, paymentSvc: ps, repos: repos}
}

// ListAR 应收台账（每行带 running balance 通过原表 sum 实现，前端再算累计）
func (h *LedgerHandler) ListAR(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	f := repository.LedgerFilter{Page: page, Size: size}
	if cid, err := strconv.ParseInt(c.Query("customer_id"), 10, 64); err == nil {
		f.CustomerID = &cid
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
	items, total, err := h.repos.ArLedger.ListAR(c.Request.Context(), f)
	if err != nil {
		Fail(c, err)
		return
	}
	OKPage(c, items, total, page, size)
}

func (h *LedgerHandler) ListAP(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	f := repository.LedgerFilter{Page: page, Size: size}
	if sid, err := strconv.ParseInt(c.Query("supplier_id"), 10, 64); err == nil {
		f.SupplierID = &sid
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
	items, total, err := h.repos.ApLedger.ListAP(c.Request.Context(), f)
	if err != nil {
		Fail(c, err)
		return
	}
	OKPage(c, items, total, page, size)
}
