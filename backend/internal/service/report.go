package service

import (
	"context"
	"time"

	"github.com/YunBright/ClearTrade/backend/internal/model"
	"github.com/YunBright/ClearTrade/backend/internal/repository"
	"gorm.io/gorm"
)

// ReportService 报表
type ReportService struct {
	db    *gorm.DB
	repos *repository.Registry
}

func NewReportService(db *gorm.DB, repos *repository.Registry) *ReportService {
	return &ReportService{db: db, repos: repos}
}

// CustomerStatementRow 客户对账单
type CustomerStatementRow struct {
	CustomerID    int64   `gorm:"column:customer_id" json:"customer_id"`
	CustomerCode  string  `gorm:"column:customer_code" json:"customer_code"`
	CustomerName  string  `gorm:"column:customer_name" json:"customer_name"`
	CreditLimit   float64 `gorm:"column:credit_limit" json:"credit_limit"`
	TotalDebit    float64 `gorm:"column:total_debit" json:"total_debit"`
	TotalCredit   float64 `gorm:"column:total_credit" json:"total_credit"`
	Balance       float64 `gorm:"column:balance" json:"balance"`
	LastTxDate    *time.Time `gorm:"column:last_transaction_date" json:"last_transaction_date,omitempty"`
}

// CustomerStatement 客户对账单
func (s *ReportService) CustomerStatement(ctx context.Context) ([]CustomerStatementRow, error) {
	var rows []CustomerStatementRow
	err := s.db.WithContext(ctx).Raw(`SELECT * FROM v_customer_statement ORDER BY customer_code`).Scan(&rows).Error
	return rows, err
}

// SupplierStatement 供应商对账单
func (s *ReportService) SupplierStatement(ctx context.Context) ([]CustomerStatementRow, error) {
	var rows []CustomerStatementRow
	err := s.db.WithContext(ctx).Raw(`SELECT supplier_id AS customer_id,
		supplier_code AS customer_code, supplier_name AS customer_name,
		0 AS credit_limit, 0 AS total_debit, 0 AS total_credit, balance,
		last_transaction_date FROM v_supplier_statement ORDER BY supplier_code`).Scan(&rows).Error
	return rows, err
}

// ProductStockRow 库存汇总
type ProductStockRow struct {
	ProductID  int64   `gorm:"column:product_id" json:"product_id"`
	ProductCode string `gorm:"column:product_code" json:"product_code"`
	ProductName string `gorm:"column:product_name" json:"product_name"`
	Spec        string `gorm:"column:spec" json:"spec"`
	BaseUnitID  int64  `gorm:"column:base_unit_id" json:"base_unit_id"`
	TotalQty    float64 `gorm:"column:total_qty" json:"total_qty"`
	AvgCost     float64 `gorm:"column:avg_cost" json:"avg_cost"`
	TotalCost   float64 `gorm:"column:total_cost" json:"total_cost"`
}

func (s *ReportService) ProductStock(ctx context.Context) ([]ProductStockRow, error) {
	var rows []ProductStockRow
	err := s.db.WithContext(ctx).Raw(`SELECT * FROM v_product_stock ORDER BY product_code`).Scan(&rows).Error
	return rows, err
}

// SalesByCustomerRow 销售排行
type SalesByCustomerRow struct {
	CustomerID    int64      `gorm:"column:customer_id" json:"customer_id"`
	CustomerCode  string     `gorm:"column:customer_code" json:"customer_code"`
	CustomerName  string     `gorm:"column:customer_name" json:"customer_name"`
	OrderCount    int        `gorm:"column:order_count" json:"order_count"`
	TotalAmount   float64    `gorm:"column:total_amount" json:"total_amount"`
	TotalQty      float64    `gorm:"column:total_qty" json:"total_qty"`
	LastOrderDate *time.Time `gorm:"column:last_order_date" json:"last_order_date,omitempty"`
}

func (s *ReportService) SalesByCustomer(ctx context.Context, from, to *time.Time) ([]SalesByCustomerRow, error) {
	q := s.db.WithContext(ctx).Table("v_sales_by_customer")
	if from != nil {
		q = q.Where("last_order_date >= ?", *from)
	}
	if to != nil {
		q = q.Where("last_order_date <= ?", *to)
	}
	var rows []SalesByCustomerRow
	err := q.Order("total_amount DESC").Scan(&rows).Error
	return rows, err
}

// InventoryMovements 库存流水（按查询条件）
func (s *ReportService) InventoryMovements(ctx context.Context, f repository.MovementFilter) ([]model.StockMovement, int64, error) {
	return s.repos.StockMovement.List(ctx, f)
}

// DashboardSummary 仪表盘汇总
type DashboardSummary struct {
	TodaySales       float64 `json:"today_sales"`
	TodayPurchases   float64 `json:"today_purchases"`
	TotalAR          float64 `json:"total_ar"`
	TotalAP          float64 `json:"total_ap"`
	LowStockProducts int64   `json:"low_stock_products"`
	OpenDocs         int64   `json:"open_docs"`
}

func (s *ReportService) DashboardSummary(ctx context.Context) (*DashboardSummary, error) {
	today := time.Now().Format("2006-01-02")
	out := &DashboardSummary{}
	row := s.db.WithContext(ctx).Raw(`
		SELECT
			COALESCE(SUM(CASE WHEN h.doc_type IN ('SO','CS') AND h.status='POSTED' AND h.biz_date = ? THEN h.final_amount END), 0) AS today_sales,
			COALESCE(SUM(CASE WHEN h.doc_type = 'PO' AND h.status='POSTED' AND h.biz_date = ? THEN h.final_amount END), 0) AS today_purchases,
			COALESCE((SELECT SUM(debit_amount - credit_amount) FROM ar_ledger), 0) AS total_ar,
			COALESCE((SELECT SUM(credit_amount - debit_amount) FROM ap_ledger), 0) AS total_ap,
			COALESCE((SELECT COUNT(*) FROM product WHERE min_stock > 0 AND enabled = true), 0) AS low_stock_products,
			COALESCE((SELECT COUNT(*) FROM doc_header WHERE status NOT IN ('POSTED','VOID')), 0) AS open_docs
		FROM doc_header h`, today, today).Row()
	if err := row.Scan(&out.TodaySales, &out.TodayPurchases, &out.TotalAR, &out.TotalAP, &out.LowStockProducts, &out.OpenDocs); err != nil {
		return nil, err
	}
	return out, nil
}
