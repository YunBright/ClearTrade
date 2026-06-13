package model

import (
	"time"

	"github.com/shopspring/decimal"
)

// SysAccount 资金账户
type SysAccount struct {
	ID              int64           `gorm:"primaryKey;column:id" json:"id"`
	Code            string          `gorm:"column:code;size:20;uniqueIndex;not null" json:"code"`
	Name            string          `gorm:"column:name;size:50;not null" json:"name"`
	AccountType     string          `gorm:"column:account_type;size:20;not null" json:"account_type"` // CASH/BANK/NOTES
	BankName        string          `gorm:"column:bank_name;size:50" json:"bank_name"`
	AccountNo       string          `gorm:"column:account_no;size:50" json:"account_no"`
	Currency        string          `gorm:"column:currency;size:3;not null;default:'CNY'" json:"currency"`
	OpeningBalance  decimal.Decimal `gorm:"column:opening_balance;type:numeric(18,2);not null;default:0" json:"opening_balance"`
	Enabled         bool            `gorm:"column:enabled;not null;default:true" json:"enabled"`
}

func (SysAccount) TableName() string { return "sys_account" }

// SysPeriod 会计期间
type SysPeriod struct {
	ID        int64     `gorm:"primaryKey;column:id" json:"id"`
	Period    string    `gorm:"column:period;size:7;uniqueIndex;not null" json:"period"`
	StartDate time.Time `gorm:"column:start_date;not null" json:"start_date"`
	EndDate   time.Time `gorm:"column:end_date;not null" json:"end_date"`
	IsClosed  bool      `gorm:"column:is_closed;not null;default:false" json:"is_closed"`
	IsCurrent bool      `gorm:"column:is_current;not null;default:false" json:"is_current"`
}

func (SysPeriod) TableName() string { return "sys_period" }

// SysNumberRule 单据编号规则
type SysNumberRule struct {
	ID            int64  `gorm:"primaryKey;column:id" json:"id"`
	DocType       string `gorm:"column:doc_type;size:20;uniqueIndex;not null" json:"doc_type"`
	Prefix        string `gorm:"column:prefix;size:10;not null" json:"prefix"`
	DateFormat    string `gorm:"column:date_format;size:20;not null;default:'YYYY-MM-DD'" json:"date_format"`
	SeqLength     int    `gorm:"column:seq_length;not null;default:4" json:"seq_length"`
	CurrentSeq    int    `gorm:"column:current_seq;not null;default:0" json:"current_seq"`
	BranchSegment string `gorm:"column:branch_segment;size:10" json:"branch_segment"`
}

func (SysNumberRule) TableName() string { return "sys_number_rule" }

// SysOption 系统选项
type SysOption struct {
	OptionKey   string `gorm:"primaryKey;column:option_key;size:50" json:"option_key"`
	OptionValue string `gorm:"column:option_value;type:text" json:"option_value"`
	Description string `gorm:"column:description;size:255" json:"description"`
}

func (SysOption) TableName() string { return "sys_option" }

// SysAuditLog 审计日志
type SysAuditLog struct {
	ID         int64     `gorm:"primaryKey;column:id" json:"id"`
	EntityType string    `gorm:"column:entity_type;size:50;not null" json:"entity_type"`
	EntityID   int64     `gorm:"column:entity_id;not null" json:"entity_id"`
	Action     string    `gorm:"column:action;size:20;not null" json:"action"`
	Payload    string    `gorm:"column:payload;type:jsonb" json:"payload"`
	OperatorID *int64    `gorm:"column:operator_id" json:"operator_id,omitempty"`
	CreatedAt  time.Time `gorm:"column:created_at;not null;default:now()" json:"created_at"`
}

func (SysAuditLog) TableName() string { return "sys_audit_log" }
