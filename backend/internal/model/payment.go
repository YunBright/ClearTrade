package model

import (
	"time"

	"github.com/shopspring/decimal"
)

// Receipt 收款单
type Receipt struct {
	ID               int64           `gorm:"primaryKey;column:id" json:"id"`
	ReceiptNo        string          `gorm:"column:receipt_no;size:50;uniqueIndex;not null" json:"receipt_no"`
	BizDate          time.Time       `gorm:"column:biz_date;not null" json:"biz_date"`
	AccountingPeriod string          `gorm:"column:accounting_period;size:7;not null" json:"accounting_period"`
	CustomerID       int64           `gorm:"column:customer_id;not null;index" json:"customer_id"`
	Amount           decimal.Decimal `gorm:"column:amount;type:numeric(18,2);not null" json:"amount"`
	PaymentMethod    string          `gorm:"column:payment_method;size:20;not null" json:"payment_method"`
	PaymentAccount   string          `gorm:"column:payment_account;size:50" json:"payment_account"`
	SourceDocType    string          `gorm:"column:source_doc_type;size:20" json:"source_doc_type"`
	SourceDocID      *int64          `gorm:"column:source_doc_id" json:"source_doc_id,omitempty"`
	SourceDocNo      string          `gorm:"column:source_doc_no;size:50" json:"source_doc_no"`
	OperatorID       *int64          `gorm:"column:operator_id" json:"operator_id,omitempty"`
	Summary          string          `gorm:"column:summary;size:500" json:"summary"`
	CreatedAt        time.Time       `gorm:"column:created_at;not null;default:now()" json:"created_at"`
}

func (Receipt) TableName() string { return "receipt" }

// Payment 付款单
type Payment struct {
	ID               int64           `gorm:"primaryKey;column:id" json:"id"`
	PaymentNo        string          `gorm:"column:payment_no;size:50;uniqueIndex;not null" json:"payment_no"`
	BizDate          time.Time       `gorm:"column:biz_date;not null" json:"biz_date"`
	AccountingPeriod string          `gorm:"column:accounting_period;size:7;not null" json:"accounting_period"`
	SupplierID       int64           `gorm:"column:supplier_id;not null;index" json:"supplier_id"`
	Amount           decimal.Decimal `gorm:"column:amount;type:numeric(18,2);not null" json:"amount"`
	PaymentMethod    string          `gorm:"column:payment_method;size:20;not null" json:"payment_method"`
	PaymentAccount   string          `gorm:"column:payment_account;size:50" json:"payment_account"`
	SourceDocType    string          `gorm:"column:source_doc_type;size:20" json:"source_doc_type"`
	SourceDocID      *int64          `gorm:"column:source_doc_id" json:"source_doc_id,omitempty"`
	SourceDocNo      string          `gorm:"column:source_doc_no;size:50" json:"source_doc_no"`
	OperatorID       *int64          `gorm:"column:operator_id" json:"operator_id,omitempty"`
	Summary          string          `gorm:"column:summary;size:500" json:"summary"`
	CreatedAt        time.Time       `gorm:"column:created_at;not null;default:now()" json:"created_at"`
}

func (Payment) TableName() string { return "payment" }

// ArLedger 应收账款台账
type ArLedger struct {
	ID            int64           `gorm:"primaryKey;column:id" json:"id"`
	CustomerID    int64           `gorm:"column:customer_id;not null;index" json:"customer_id"`
	BizDate       time.Time       `gorm:"column:biz_date;not null" json:"biz_date"`
	EntryType     string          `gorm:"column:entry_type;size:20;not null" json:"entry_type"` // SALE/RETURN/RECEIPT/ADJUST
	SourceDocType string          `gorm:"column:source_doc_type;size:20" json:"source_doc_type"`
	SourceDocID   *int64          `gorm:"column:source_doc_id" json:"source_doc_id,omitempty"`
	SourceDocNo   string          `gorm:"column:source_doc_no;size:50" json:"source_doc_no"`
	DebitAmount   decimal.Decimal `gorm:"column:debit_amount;type:numeric(18,2);not null;default:0" json:"debit_amount"`
	CreditAmount  decimal.Decimal `gorm:"column:credit_amount;type:numeric(18,2);not null;default:0" json:"credit_amount"`
	Balance       decimal.Decimal `gorm:"column:balance;type:numeric(18,2);not null" json:"balance"`
	OperatorID    *int64          `gorm:"column:operator_id" json:"operator_id,omitempty"`
	Remark        string          `gorm:"column:remark;size:500" json:"remark"`
	CreatedAt     time.Time       `gorm:"column:created_at;not null;default:now()" json:"created_at"`
}

func (ArLedger) TableName() string { return "ar_ledger" }

// ApLedger 应付账款台账
type ApLedger struct {
	ID            int64           `gorm:"primaryKey;column:id" json:"id"`
	SupplierID    int64           `gorm:"column:supplier_id;not null;index" json:"supplier_id"`
	BizDate       time.Time       `gorm:"column:biz_date;not null" json:"biz_date"`
	EntryType     string          `gorm:"column:entry_type;size:20;not null" json:"entry_type"` // PURCHASE/RETURN/PAYMENT/ADJUST
	SourceDocType string          `gorm:"column:source_doc_type;size:20" json:"source_doc_type"`
	SourceDocID   *int64          `gorm:"column:source_doc_id" json:"source_doc_id,omitempty"`
	SourceDocNo   string          `gorm:"column:source_doc_no;size:50" json:"source_doc_no"`
	DebitAmount   decimal.Decimal `gorm:"column:debit_amount;type:numeric(18,2);not null;default:0" json:"debit_amount"`
	CreditAmount  decimal.Decimal `gorm:"column:credit_amount;type:numeric(18,2);not null;default:0" json:"credit_amount"`
	Balance       decimal.Decimal `gorm:"column:balance;type:numeric(18,2);not null" json:"balance"`
	OperatorID    *int64          `gorm:"column:operator_id" json:"operator_id,omitempty"`
	Remark        string          `gorm:"column:remark;size:500" json:"remark"`
	CreatedAt     time.Time       `gorm:"column:created_at;not null;default:now()" json:"created_at"`
}

func (ApLedger) TableName() string { return "ap_ledger" }
