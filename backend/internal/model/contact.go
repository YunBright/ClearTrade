package model

import (
	"time"

	"github.com/shopspring/decimal"
)

// Customer 客户档案
type Customer struct {
	ID                int64           `gorm:"primaryKey;column:id" json:"id"`
	Code              string          `gorm:"column:code;size:20;uniqueIndex;not null" json:"code"`
	Name              string          `gorm:"column:name;size:100;not null" json:"name"`
	FullName          string          `gorm:"column:full_name;size:200" json:"full_name"`
	UnitType          string          `gorm:"column:unit_type;size:20;not null;default:'市区'" json:"unit_type"`
	RegionID          *int64          `gorm:"column:region_id;index" json:"region_id,omitempty"`
	BranchID          *int64          `gorm:"column:branch_id;index" json:"branch_id,omitempty"`
	ContactPerson     string          `gorm:"column:contact_person;size:50" json:"contact_person"`
	Phone             string          `gorm:"column:phone;size:50" json:"phone"`
	Fax               string          `gorm:"column:fax;size:50" json:"fax"`
	Address           string          `gorm:"column:address;size:255" json:"address"`
	CreditLimit       decimal.Decimal `gorm:"column:credit_limit;type:numeric(18,2);not null;default:0" json:"credit_limit"`
	IsSupplier        bool            `gorm:"column:is_supplier;not null;default:false" json:"is_supplier"`
	DefaultPriceLevel string          `gorm:"column:default_price_level;size:20" json:"default_price_level"`
	DefaultSalesmanID *int64          `gorm:"column:default_salesman_id" json:"default_salesman_id,omitempty"`
	SettlementType    string          `gorm:"column:settlement_type;size:20;not null;default:'现金'" json:"settlement_type"`
	TaxNo             string          `gorm:"column:tax_no;size:50" json:"tax_no"`
	BankAccount       string          `gorm:"column:bank_account;size:50" json:"bank_account"`
	Enabled           bool            `gorm:"column:enabled;not null;default:true" json:"enabled"`
	CreatedAt         time.Time       `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt         time.Time       `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`
}

func (Customer) TableName() string { return "customer" }

// Supplier 供应商档案
type Supplier struct {
	ID                int64      `gorm:"primaryKey;column:id" json:"id"`
	Code              string     `gorm:"column:code;size:20;uniqueIndex;not null" json:"code"`
	Name              string     `gorm:"column:name;size:100;not null" json:"name"`
	FullName          string     `gorm:"column:full_name;size:200" json:"full_name"`
	UnitType          string     `gorm:"column:unit_type;size:20;not null;default:'市区'" json:"unit_type"`
	RegionID          *int64     `gorm:"column:region_id;index" json:"region_id,omitempty"`
	BranchID          *int64     `gorm:"column:branch_id" json:"branch_id,omitempty"`
	ContactPerson     string     `gorm:"column:contact_person;size:50" json:"contact_person"`
	Phone             string     `gorm:"column:phone;size:50" json:"phone"`
	Fax               string     `gorm:"column:fax;size:50" json:"fax"`
	Address           string     `gorm:"column:address;size:255" json:"address"`
	IsCustomer        bool       `gorm:"column:is_customer;not null;default:false" json:"is_customer"`
	DefaultPurchaserID *int64    `gorm:"column:default_purchaser_id" json:"default_purchaser_id,omitempty"`
	SettlementType    string     `gorm:"column:settlement_type;size:20;not null;default:'现金'" json:"settlement_type"`
	TaxNo             string     `gorm:"column:tax_no;size:50" json:"tax_no"`
	BankAccount       string     `gorm:"column:bank_account;size:50" json:"bank_account"`
	Enabled           bool       `gorm:"column:enabled;not null;default:true" json:"enabled"`
	CreatedAt         time.Time  `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt         time.Time  `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`
}

func (Supplier) TableName() string { return "supplier" }
