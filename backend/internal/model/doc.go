package model

import (
	"time"

	"github.com/shopspring/decimal"
)

// DocHeader 单据主表（PO/CT/SO/ST/CS 统一）
type DocHeader struct {
	ID               int64           `gorm:"primaryKey;column:id" json:"id"`
	DocType          string          `gorm:"column:doc_type;size:20;not null;index:idx_doc_type_date" json:"doc_type"`
	DocNo            string          `gorm:"column:doc_no;size:50;uniqueIndex;not null" json:"doc_no"`
	BizDate          time.Time       `gorm:"column:biz_date;not null" json:"biz_date"`
	AccountingPeriod string          `gorm:"column:accounting_period;size:7;not null" json:"accounting_period"`
	BranchID         *int64          `gorm:"column:branch_id" json:"branch_id,omitempty"`
	WarehouseID      *int64          `gorm:"column:warehouse_id" json:"warehouse_id,omitempty"`
	PartyType        string          `gorm:"column:party_type;size:10;not null" json:"party_type"` // CUSTOMER / SUPPLIER
	PartyID          int64           `gorm:"column:party_id;not null" json:"party_id"`
	PartyName        string          `gorm:"column:party_name;size:100;not null" json:"party_name"`
	InvoiceType      string          `gorm:"column:invoice_type;size:20;not null;default:'收据'" json:"invoice_type"`
	ContactPerson    string          `gorm:"column:contact_person;size:50" json:"contact_person"`
	Phone            string          `gorm:"column:phone;size:50" json:"phone"`
	Fax              string          `gorm:"column:fax;size:50" json:"fax"`
	DeliveryAddr     string          `gorm:"column:delivery_addr;size:255" json:"delivery_addr"`
	DocDiscount      decimal.Decimal `gorm:"column:doc_discount;type:numeric(8,4);not null;default:100" json:"doc_discount"`
	TicketNo         string          `gorm:"column:ticket_no;size:50" json:"ticket_no"`
	InvoiceAmount    decimal.Decimal `gorm:"column:invoice_amount;type:numeric(18,2);not null;default:0" json:"invoice_amount"`
	PaymentTermDays  *int            `gorm:"column:payment_term_days" json:"payment_term_days,omitempty"`
	PaymentDueDate   *time.Time      `gorm:"column:payment_due_date" json:"payment_due_date,omitempty"`
	PartyArAmount    decimal.Decimal `gorm:"column:party_ar_amount;type:numeric(18,2);not null;default:0" json:"party_ar_amount"`
	RefundType       string          `gorm:"column:refund_type;size:20" json:"refund_type"`
	PaymentMethod    string          `gorm:"column:payment_method;size:20" json:"payment_method"`
	PaymentAccount   string          `gorm:"column:payment_account;size:50" json:"payment_account"`
	SourceDocType    string          `gorm:"column:source_doc_type;size:20" json:"source_doc_type"`
	SourceDocID      *int64          `gorm:"column:source_doc_id" json:"source_doc_id,omitempty"`
	SourceDocNo      string          `gorm:"column:source_doc_no;size:50" json:"source_doc_no"`
	Status           string          `gorm:"column:status;size:20;not null;default:'DRAFT';index" json:"status"`
	PostedAt         *time.Time      `gorm:"column:posted_at" json:"posted_at,omitempty"`
	DepartmentID     *int64          `gorm:"column:department_id" json:"department_id,omitempty"`
	SalesmanID       *int64          `gorm:"column:salesman_id" json:"salesman_id,omitempty"`
	OperatorID       *int64          `gorm:"column:operator_id" json:"operator_id,omitempty"`
	Summary          string          `gorm:"column:summary;size:500" json:"summary"`
	TotalQty         decimal.Decimal `gorm:"column:total_qty;type:numeric(18,4);not null;default:0" json:"total_qty"`
	TotalAmount      decimal.Decimal `gorm:"column:total_amount;type:numeric(18,2);not null;default:0" json:"total_amount"`
	TotalTax         decimal.Decimal `gorm:"column:total_tax;type:numeric(18,2);not null;default:0" json:"total_tax"`
	FinalAmount      decimal.Decimal `gorm:"column:final_amount;type:numeric(18,2);not null;default:0" json:"final_amount"`
	CreatedAt        time.Time       `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	CreatedBy        *int64          `gorm:"column:created_by" json:"created_by,omitempty"`
	UpdatedAt        time.Time       `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`
	UpdatedBy        *int64          `gorm:"column:updated_by" json:"updated_by,omitempty"`
	Version          int             `gorm:"column:version;not null;default:1" json:"version"`
}

func (DocHeader) TableName() string { return "doc_header" }

// DocLine 单据明细
type DocLine struct {
	ID              int64           `gorm:"primaryKey;column:id" json:"id"`
	DocID           int64           `gorm:"column:doc_id;not null;index" json:"doc_id"`
	LineNo          int             `gorm:"column:line_no;not null" json:"line_no"`
	ProductID       int64           `gorm:"column:product_id;not null;index" json:"product_id"`
	ProductCode     string          `gorm:"column:product_code;size:32;not null" json:"product_code"`
	ProductName     string          `gorm:"column:product_name;size:100;not null" json:"product_name"`
	Spec            string          `gorm:"column:spec;size:50" json:"spec"`
	UnitID          *int64          `gorm:"column:unit_id" json:"unit_id,omitempty"`
	UnitName        string          `gorm:"column:unit_name;size:20" json:"unit_name"`
	Quantity        decimal.Decimal `gorm:"column:quantity;type:numeric(18,4);not null" json:"quantity"`
	// BaseQuantity 折算到商品基本单位的数量(stock_balance / stock_movement 加减口径);
	// = Quantity × product_unit.conversion;若 UnitID 等于基本单位或为空则 = Quantity。
	BaseQuantity    decimal.Decimal `gorm:"column:base_quantity;type:numeric(18,4);not null;default:0" json:"base_quantity"`
	OriginalPrice   decimal.Decimal `gorm:"column:original_price;type:numeric(18,4);not null;default:0" json:"original_price"`
	DiscountRate    decimal.Decimal `gorm:"column:discount_rate;type:numeric(8,4);not null;default:100" json:"discount_rate"`
	UnitPrice       decimal.Decimal `gorm:"column:unit_price;type:numeric(18,4);not null" json:"unit_price"`
	Amount          decimal.Decimal `gorm:"column:amount;type:numeric(18,2);not null" json:"amount"`
	TaxRate         decimal.Decimal `gorm:"column:tax_rate;type:numeric(8,4);not null;default:0" json:"tax_rate"`
	TaxAmount       decimal.Decimal `gorm:"column:tax_amount;type:numeric(18,2);not null;default:0" json:"tax_amount"`
	AmountWithTax   decimal.Decimal `gorm:"column:amount_with_tax;type:numeric(18,2);not null" json:"amount_with_tax"`
	IsGift          bool            `gorm:"column:is_gift;not null;default:false" json:"is_gift"`
	BatchNo         string          `gorm:"column:batch_no;size:50" json:"batch_no"`
	ProductionDate  *time.Time      `gorm:"column:production_date" json:"production_date,omitempty"`
	ExpireDate      *time.Time      `gorm:"column:expire_date" json:"expire_date,omitempty"`
	IsReturn        bool            `gorm:"column:is_return;not null;default:false" json:"is_return"`
	ReturnReason    string          `gorm:"column:return_reason;size:255" json:"return_reason"`
	Remark          string          `gorm:"column:remark;size:500" json:"remark"`
	SourceLineID    *int64          `gorm:"column:source_line_id" json:"source_line_id,omitempty"`
	CreatedAt       time.Time       `gorm:"column:created_at;not null;default:now()" json:"created_at"`
}

func (DocLine) TableName() string { return "doc_line" }
