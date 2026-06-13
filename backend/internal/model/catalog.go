package model

import (
	"time"

	"github.com/shopspring/decimal"
)

// ProductCategory 商品分类（树形）
type ProductCategory struct {
	ID        int64     `gorm:"primaryKey;column:id" json:"id"`
	Code      string    `gorm:"column:code;size:20;uniqueIndex;not null" json:"code"`
	Name      string    `gorm:"column:name;size:50;not null" json:"name"`
	ParentID  *int64    `gorm:"column:parent_id;index" json:"parent_id,omitempty"`
	IsLeaf    bool      `gorm:"column:is_leaf;not null;default:true" json:"is_leaf"`
	Enabled   bool      `gorm:"column:enabled;not null;default:true" json:"enabled"`
	CreatedAt time.Time `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`
}

func (ProductCategory) TableName() string { return "product_category" }

// Unit 商品单位
type Unit struct {
	ID        int64     `gorm:"primaryKey;column:id" json:"id"`
	Code      string    `gorm:"column:code;size:20;uniqueIndex;not null" json:"code"`
	Name      string    `gorm:"column:name;size:20;not null" json:"name"`
	IsBase    bool      `gorm:"column:is_base;not null;default:false" json:"is_base"`
	Enabled   bool      `gorm:"column:enabled;not null;default:true" json:"enabled"`
	CreatedAt time.Time `gorm:"column:created_at;not null;default:now()" json:"created_at"`
}

func (Unit) TableName() string { return "unit" }

// Warehouse 仓库
type Warehouse struct {
	ID        int64     `gorm:"primaryKey;column:id" json:"id"`
	Code      string    `gorm:"column:code;size:20;uniqueIndex;not null" json:"code"`
	Name      string    `gorm:"column:name;size:50;not null" json:"name"`
	BranchID  *int64    `gorm:"column:branch_id;index" json:"branch_id,omitempty"`
	ManagerID *int64    `gorm:"column:manager_id" json:"manager_id,omitempty"`
	IsDefault bool      `gorm:"column:is_default;not null;default:false" json:"is_default"`
	Enabled   bool      `gorm:"column:enabled;not null;default:true" json:"enabled"`
	CreatedAt time.Time `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`
}

func (Warehouse) TableName() string { return "warehouse" }

// Product 商品档案
type Product struct {
	ID            int64           `gorm:"primaryKey;column:id" json:"id"`
	Code          string          `gorm:"column:code;size:32;uniqueIndex;not null" json:"code"`
	Name          string          `gorm:"column:name;size:100;not null" json:"name"`
	Spec          string          `gorm:"column:spec;size:50" json:"spec"`
	ShortName     string          `gorm:"column:short_name;size:50" json:"short_name"`
	CategoryID    int64           `gorm:"column:category_id;not null;index" json:"category_id"`
	Attribute     string          `gorm:"column:attribute;size:20;not null;default:'库存商品'" json:"attribute"`
	BaseUnitID    int64           `gorm:"column:base_unit_id;not null" json:"base_unit_id"`
	CostMethod    string          `gorm:"column:cost_method;size:20;not null;default:'移动加权法'" json:"cost_method"`
	BatchManaged  bool            `gorm:"column:batch_managed;not null;default:false" json:"batch_managed"`
	PurchasePrice decimal.Decimal `gorm:"column:purchase_price;type:numeric(18,4);not null;default:0" json:"purchase_price"`
	SalePrice     decimal.Decimal `gorm:"column:sale_price;type:numeric(18,4);not null;default:0" json:"sale_price"`
	MinStock      decimal.Decimal `gorm:"column:min_stock;type:numeric(18,4);not null;default:0" json:"min_stock"`
	MaxStock      *decimal.Decimal `gorm:"column:max_stock;type:numeric(18,4)" json:"max_stock,omitempty"`
	Enabled       bool            `gorm:"column:enabled;not null;default:true" json:"enabled"`
	Remark        string          `gorm:"column:remark;type:text" json:"remark"`
	CreatedAt     time.Time       `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt     time.Time       `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`
}

func (Product) TableName() string { return "product" }

// ProductUnit 商品多单位
type ProductUnit struct {
	ID            int64           `gorm:"primaryKey;column:id" json:"id"`
	ProductID     int64           `gorm:"column:product_id;not null;uniqueIndex:idx_pu_product_unit" json:"product_id"`
	UnitID        int64           `gorm:"column:unit_id;not null;uniqueIndex:idx_pu_product_unit" json:"unit_id"`
	IsBase        bool            `gorm:"column:is_base;not null;default:false" json:"is_base"`
	Conversion    decimal.Decimal `gorm:"column:conversion;type:numeric(18,4);not null;default:1" json:"conversion"`
	PurchasePrice *decimal.Decimal `gorm:"column:purchase_price;type:numeric(18,4)" json:"purchase_price,omitempty"`
	SalePrice     *decimal.Decimal `gorm:"column:sale_price;type:numeric(18,4)" json:"sale_price,omitempty"`
	IsDefault     bool            `gorm:"column:is_default;not null;default:false" json:"is_default"`
}

func (ProductUnit) TableName() string { return "product_unit" }
