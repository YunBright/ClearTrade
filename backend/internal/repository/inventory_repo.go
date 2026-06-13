package repository

import (
	"context"
	"time"

	"github.com/YunBright/ClearTrade/backend/internal/model"
	"gorm.io/gorm"
)

// StockBalanceRepo
type StockBalanceRepo struct{ *BaseRepo[model.StockBalance] }

func NewStockBalanceRepo(db *gorm.DB) *StockBalanceRepo {
	return &StockBalanceRepo{NewBaseRepo[model.StockBalance](db, "stock_balance")}
}

// ByProductWarehouse 查某商品某仓库的所有批次
func (r *StockBalanceRepo) ByProductWarehouse(ctx context.Context, productID, warehouseID int64) ([]model.StockBalance, error) {
	var bs []model.StockBalance
	err := r.DB.WithContext(ctx).Table(r.TableName).
		Where("product_id = ? AND warehouse_id = ?", productID, warehouseID).
		Order("production_date ASC NULLS LAST, id ASC").
		Find(&bs).Error
	return bs, err
}

// StockMovementRepo
type StockMovementRepo struct{ *BaseRepo[model.StockMovement] }

func NewStockMovementRepo(db *gorm.DB) *StockMovementRepo {
	return &StockMovementRepo{NewBaseRepo[model.StockMovement](db, "stock_movement")}
}

// MovementFilter 库存流水查询
type MovementFilter struct {
	ProductID   *int64
	WarehouseID *int64
	MovementType string
	From        *time.Time
	To          *time.Time
	Page        int
	Size        int
}

// List 库存流水列表
func (r *StockMovementRepo) List(ctx context.Context, f MovementFilter) ([]model.StockMovement, int64, error) {
	q := r.DB.WithContext(ctx).Table(r.TableName)
	if f.ProductID != nil {
		q = q.Where("product_id = ?", *f.ProductID)
	}
	if f.WarehouseID != nil {
		q = q.Where("warehouse_id = ?", *f.WarehouseID)
	}
	if f.MovementType != "" {
		q = q.Where("movement_type = ?", f.MovementType)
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
	if f.Size < 1 || f.Size > 500 {
		f.Size = 50
	}
	var ms []model.StockMovement
	if err := q.Order("biz_date DESC, id DESC").
		Offset((f.Page - 1) * f.Size).Limit(f.Size).
		Find(&ms).Error; err != nil {
		return nil, 0, err
	}
	return ms, total, nil
}
