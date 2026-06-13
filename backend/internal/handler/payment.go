package handler

import (
	"strconv"
	"time"

	"github.com/YunBright/ClearTrade/backend/internal/errs"
	"github.com/YunBright/ClearTrade/backend/internal/repository"
	"github.com/YunBright/ClearTrade/backend/internal/service"
	"github.com/gin-gonic/gin"
)

// ReceiptHandler 收款单
type ReceiptHandler struct{ svc *service.ReceiptService }

func NewReceiptHandler(svc *service.ReceiptService) *ReceiptHandler { return &ReceiptHandler{svc: svc} }

func (h *ReceiptHandler) List(c *gin.Context) {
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
	items, total, err := h.svc.List(c.Request.Context(), f)
	if err != nil {
		Fail(c, err)
		return
	}
	OKPage(c, items, total, page, size)
}

func (h *ReceiptHandler) Get(c *gin.Context) {
	id, _ := parseID(c)
	m, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, m)
}

func (h *ReceiptHandler) Create(c *gin.Context) {
	var req service.CreateReceiptReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, errs.Wrap(errs.ErrInvalidInput.Code, "请求体无效", 400, err))
		return
	}
	m, err := h.svc.Create(c.Request.Context(), req)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, m)
}

func (h *ReceiptHandler) Delete(c *gin.Context) {
	id, _ := parseID(c)
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		Fail(c, err)
		return
	}
	OK(c, gin.H{"id": id})
}

// PaymentHandler 付款单
type PaymentHandler struct{ svc *service.PaymentService }

func NewPaymentHandler(svc *service.PaymentService) *PaymentHandler { return &PaymentHandler{svc: svc} }

func (h *PaymentHandler) List(c *gin.Context) {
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
	items, total, err := h.svc.List(c.Request.Context(), f)
	if err != nil {
		Fail(c, err)
		return
	}
	OKPage(c, items, total, page, size)
}

func (h *PaymentHandler) Get(c *gin.Context) {
	id, _ := parseID(c)
	m, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, m)
}

func (h *PaymentHandler) Create(c *gin.Context) {
	var req service.CreatePaymentReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, errs.Wrap(errs.ErrInvalidInput.Code, "请求体无效", 400, err))
		return
	}
	m, err := h.svc.Create(c.Request.Context(), req)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, m)
}

func (h *PaymentHandler) Delete(c *gin.Context) {
	id, _ := parseID(c)
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		Fail(c, err)
		return
	}
	OK(c, gin.H{"id": id})
}
