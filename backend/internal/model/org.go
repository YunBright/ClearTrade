// Package model 领域模型（GORM 实体）
//
// 所有表都遵循统一约定：
//  - id BIGSERIAL PRIMARY KEY
//  - created_at/updated_at TIMESTAMPTZ
//  - 软删：enabled BOOLEAN DEFAULT TRUE
//  - 金额：NUMERIC(18,2)；数量/成本：NUMERIC(18,4)
//  - 关联：用 gorm foreignkey / references
package model

import (
	"time"

	"github.com/shopspring/decimal"
)

// ---------- 一、基础资料域 ----------

// Branch 分支机构
type Branch struct {
	ID        int64     `gorm:"primaryKey;column:id" json:"id"`
	Code      string    `gorm:"column:code;size:20;uniqueIndex;not null" json:"code"`
	Name      string    `gorm:"column:name;size:100;not null" json:"name"`
	IsHead    bool      `gorm:"column:is_head;not null;default:false" json:"is_head"`
	Address   string    `gorm:"column:address;size:255" json:"address"`
	Phone     string    `gorm:"column:phone;size:50" json:"phone"`
	Enabled   bool      `gorm:"column:enabled;not null;default:true" json:"enabled"`
	CreatedAt time.Time `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`
}

func (Branch) TableName() string { return "branch" }

// Department 部门
type Department struct {
	ID         int64      `gorm:"primaryKey;column:id" json:"id"`
	BranchID   int64      `gorm:"column:branch_id;not null;index" json:"branch_id"`
	Code       string     `gorm:"column:code;size:20;not null" json:"code"`
	Name       string     `gorm:"column:name;size:50;not null" json:"name"`
	ParentID   *int64     `gorm:"column:parent_id;index" json:"parent_id,omitempty"`
	Enabled    bool       `gorm:"column:enabled;not null;default:true" json:"enabled"`
	CreatedAt  time.Time  `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt  time.Time  `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`
}

func (Department) TableName() string { return "department" }

// Employee 职员（兼业务员）
type Employee struct {
	ID           int64     `gorm:"primaryKey;column:id" json:"id"`
	Code         string    `gorm:"column:code;size:20;uniqueIndex;not null" json:"code"`
	Name         string    `gorm:"column:name;size:50;not null" json:"name"`
	Gender       string    `gorm:"column:gender;size:1;not null" json:"gender"` // M/F
	Category     string    `gorm:"column:category;size:20;not null;default:'业务员'" json:"category"`
	DepartmentID *int64    `gorm:"column:department_id;index" json:"department_id,omitempty"`
	BranchID     *int64    `gorm:"column:branch_id;index" json:"branch_id,omitempty"`
	IsSalesman   bool      `gorm:"column:is_salesman;not null;default:true" json:"is_salesman"`
	Mobile       string    `gorm:"column:mobile;size:50" json:"mobile"`
	Enabled      bool      `gorm:"column:enabled;not null;default:true" json:"enabled"`
	CreatedAt    time.Time `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`
}

func (Employee) TableName() string { return "employee" }

// SysUser 系统用户（1:1 关联 employee）
type SysUser struct {
	ID           int64      `gorm:"primaryKey;column:id" json:"id"`
	EmployeeID   int64      `gorm:"column:employee_id;uniqueIndex;not null" json:"employee_id"`
	Username     string     `gorm:"column:username;size:50;uniqueIndex;not null" json:"username"`
	PasswordHash string     `gorm:"column:password_hash;size:255;not null" json:"-"`
	Role         string     `gorm:"column:role;size:20;not null;default:'admin'" json:"role"`
	Enabled      bool       `gorm:"column:enabled;not null;default:true" json:"enabled"`
	LastLoginAt  *time.Time `gorm:"column:last_login_at" json:"last_login_at,omitempty"`
	CreatedAt    time.Time  `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt    time.Time  `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`
}

func (SysUser) TableName() string { return "sys_user" }

// Region 地区（树形）
type Region struct {
	ID        int64     `gorm:"primaryKey;column:id" json:"id"`
	Code      string    `gorm:"column:code;size:20;uniqueIndex;not null" json:"code"`
	Name      string    `gorm:"column:name;size:50;not null" json:"name"`
	ParentID  *int64    `gorm:"column:parent_id;index" json:"parent_id,omitempty"`
	Level     int16     `gorm:"column:level;not null;default:1" json:"level"`
	Enabled   bool      `gorm:"column:enabled;not null;default:true" json:"enabled"`
	CreatedAt time.Time `gorm:"column:created_at;not null;default:now()" json:"created_at"`
}

func (Region) TableName() string { return "region" }

// _ 抑制未使用导入
var _ = decimal.Zero
