package repository

import (
	"context"
	"time"

	"github.com/YunBright/ClearTrade/backend/internal/model"
	"gorm.io/gorm"
)

// ReceiptRepo
type ReceiptRepo struct{ *BaseRepo[model.Receipt] }

func NewReceiptRepo(db *gorm.DB) *ReceiptRepo {
	return &ReceiptRepo{NewBaseRepo[model.Receipt](db, "receipt")}
}

// PaymentRepo
type PaymentRepo struct{ *BaseRepo[model.Payment] }

func NewPaymentRepo(db *gorm.DB) *PaymentRepo {
	return &PaymentRepo{NewBaseRepo[model.Payment](db, "payment")}
}

// ArLedgerRepo
type ArLedgerRepo struct{ *BaseRepo[model.ArLedger] }

func NewArLedgerRepo(db *gorm.DB) *ArLedgerRepo {
	return &ArLedgerRepo{NewBaseRepo[model.ArLedger](db, "ar_ledger")}
}

// ApLedgerRepo
type ApLedgerRepo struct{ *BaseRepo[model.ApLedger] }

func NewApLedgerRepo(db *gorm.DB) *ApLedgerRepo {
	return &ApLedgerRepo{NewBaseRepo[model.ApLedger](db, "ap_ledger")}
}

// LedgerFilter 通用过滤
type LedgerFilter struct {
	CustomerID *int64
	SupplierID *int64
	From       *time.Time
	To         *time.Time
	Page       int
	Size       int
}

// ListAR 应收账款流水
func (r *ArLedgerRepo) ListAR(ctx context.Context, f LedgerFilter) ([]model.ArLedger, int64, error) {
	q := r.DB.WithContext(ctx).Table(r.TableName)
	if f.CustomerID != nil {
		q = q.Where("customer_id = ?", *f.CustomerID)
	}
	if f.From != nil {
		q = q.Where("biz_date >= ?", *f.From)
	}
	if f.To != nil {
		q = q.Where("biz_date <= ?", *f.To)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if f.Page < 1 {
		f.Page = 1
	}
	if f.Size < 1 || f.Size > 200 {
		f.Size = 50
	}
	var ls []model.ArLedger
	if err := q.Order("biz_date DESC, id DESC").
		Offset((f.Page - 1) * f.Size).Limit(f.Size).
		Find(&ls).Error; err != nil {
		return nil, 0, err
	}
	return ls, total, nil
}

// ListAP 应付账款流水
func (r *ApLedgerRepo) ListAP(ctx context.Context, f LedgerFilter) ([]model.ApLedger, int64, error) {
	q := r.DB.WithContext(ctx).Table(r.TableName)
	if f.SupplierID != nil {
		q = q.Where("supplier_id = ?", *f.SupplierID)
	}
	if f.From != nil {
		q = q.Where("biz_date >= ?", *f.From)
	}
	if f.To != nil {
		q = q.Where("biz_date <= ?", *f.To)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if f.Page < 1 {
		f.Page = 1
	}
	if f.Size < 1 || f.Size > 200 {
		f.Size = 50
	}
	var ls []model.ApLedger
	if err := q.Order("biz_date DESC, id DESC").
		Offset((f.Page - 1) * f.Size).Limit(f.Size).
		Find(&ls).Error; err != nil {
		return nil, 0, err
	}
	return ls, total, nil
}
