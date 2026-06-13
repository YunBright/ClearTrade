package model

import (
	"time"

	"github.com/shopspring/decimal"
)

// StockBalance 库存余额（按商品+仓库+批号）
type StockBalance struct {
	ID             int64           `gorm:"primaryKey;column:id" json:"id"`
	ProductID      int64           `gorm:"column:product_id;not null;index" json:"product_id"`
	WarehouseID    int64           `gorm:"column:warehouse_id;not null;index" json:"warehouse_id"`
	BatchNo        string          `gorm:"column:batch_no;size:50" json:"batch_no"`
	ProductionDate *time.Time      `gorm:"column:production_date" json:"production_date,omitempty"`
	ExpireDate     *time.Time      `gorm:"column:expire_date" json:"expire_date,omitempty"`
	Quantity       decimal.Decimal `gorm:"column:quantity;type:numeric(18,4);not null;default:0" json:"quantity"`
	CostPrice      decimal.Decimal `gorm:"column:cost_price;type:numeric(18,4);not null;default:0" json:"cost_price"`
	TotalCost      decimal.Decimal `gorm:"column:total_cost;type:numeric(18,4);not null;default:0" json:"total_cost"`
	UpdatedAt      time.Time       `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`
}

func (StockBalance) TableName() string { return "stock_balance" }

// StockMovement 库存移动流水
type StockMovement struct {
	ID            int64           `gorm:"primaryKey;column:id" json:"id"`
	MovementNo    string          `gorm:"column:movement_no;size:50;uniqueIndex;not null" json:"movement_no"`
	MovementType  string          `gorm:"column:movement_type;size:20;not null" json:"movement_type"`
	SourceType    string          `gorm:"column:source_type;size:20;not null" json:"source_type"`
	SourceID      int64           `gorm:"column:source_id;not null" json:"source_id"`
	SourceNo      string          `gorm:"column:source_no;size:50;not null" json:"source_no"`
	ProductID     int64           `gorm:"column:product_id;not null;index" json:"product_id"`
	WarehouseID   int64           `gorm:"column:warehouse_id;not null;index" json:"warehouse_id"`
	BatchNo       string          `gorm:"column:batch_no;size:50" json:"batch_no"`
	ProductionDate *time.Time     `gorm:"column:production_date" json:"production_date,omitempty"`
	ExpireDate    *time.Time      `gorm:"column:expire_date" json:"expire_date,omitempty"`
	Quantity      decimal.Decimal `gorm:"column:quantity;type:numeric(18,4);not null" json:"quantity"`
	UnitID        *int64          `gorm:"column:unit_id" json:"unit_id,omitempty"`
	CostPrice     decimal.Decimal `gorm:"column:cost_price;type:numeric(18,4);not null" json:"cost_price"`
	TotalCost     decimal.Decimal `gorm:"column:total_cost;type:numeric(18,4);not null" json:"total_cost"`
	SalePrice     *decimal.Decimal `gorm:"column:sale_price;type:numeric(18,4)" json:"sale_price,omitempty"`
	RefMovementID *int64          `gorm:"column:ref_movement_id" json:"ref_movement_id,omitempty"`
	BizDate       time.Time       `gorm:"column:biz_date;not null" json:"biz_date"`
	OperatorID    *int64          `gorm:"column:operator_id" json:"operator_id,omitempty"`
	Remark        string          `gorm:"column:remark;type:text" json:"remark"`
	CreatedAt     time.Time       `gorm:"column:created_at;not null;default:now()" json:"created_at"`
}

func (StockMovement) TableName() string { return "stock_movement" }
