package handler

import (
	"strconv"
	"time"

	"github.com/YunBright/ClearTrade/backend/internal/repository"
	"github.com/YunBright/ClearTrade/backend/internal/service"
	"github.com/gin-gonic/gin"
)

// ReportHandler 报表
type ReportHandler struct{ svc *service.ReportService }

func NewReportHandler(svc *service.ReportService) *ReportHandler { return &ReportHandler{svc: svc} }

func (h *ReportHandler) CustomerStatement(c *gin.Context) {
	rows, err := h.svc.CustomerStatement(c.Request.Context())
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, rows)
}

func (h *ReportHandler) SupplierStatement(c *gin.Context) {
	rows, err := h.svc.SupplierStatement(c.Request.Context())
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, rows)
}

func (h *ReportHandler) ProductStock(c *gin.Context) {
	rows, err := h.svc.ProductStock(c.Request.Context())
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, rows)
}

func (h *ReportHandler) SalesByCustomer(c *gin.Context) {
	var from, to *time.Time
	if s := c.Query("from"); s != "" {
		if t, err := time.Parse("2006-01-02", s); err == nil {
			from = &t
		}
	}
	if s := c.Query("to"); s != "" {
		if t, err := time.Parse("2006-01-02", s); err == nil {
			to = &t
		}
	}
	rows, err := h.svc.SalesByCustomer(c.Request.Context(), from, to)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, rows)
}

func (h *ReportHandler) InventoryMovements(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "50"))
	f := repository.MovementFilter{Page: page, Size: size}
	if s := c.Query("product_id"); s != "" {
		if pid, err := strconv.ParseInt(s, 10, 64); err == nil {
			f.ProductID = &pid
		}
	}
	if s := c.Query("warehouse_id"); s != "" {
		if wid, err := strconv.ParseInt(s, 10, 64); err == nil {
			f.WarehouseID = &wid
		}
	}
	if s := c.Query("from"); s != "" {
		if t, err := time.Parse("2006-01-02", s); err == nil {
			f.From = &t
		}
	}
	if s := c.Query("to"); s != "" {
		if t, err := time.Parse("2006-01-02", s); err == nil {
			f.To = &t
		}
	}
	f.MovementType = c.Query("type")
	items, total, err := h.svc.InventoryMovements(c.Request.Context(), f)
	if err != nil {
		Fail(c, err)
		return
	}
	OKPage(c, items, total, page, size)
}

func (h *ReportHandler) DashboardSummary(c *gin.Context) {
	out, err := h.svc.DashboardSummary(c.Request.Context())
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, out)
}
