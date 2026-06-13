package repository

import (
	"github.com/YunBright/ClearTrade/backend/internal/model"
	"gorm.io/gorm"
)

// BranchRepo
type BranchRepo struct{ *BaseRepo[model.Branch] }

func NewBranchRepo(db *gorm.DB) *BranchRepo {
	return &BranchRepo{NewBaseRepo[model.Branch](db, "branch")}
}

// DepartmentRepo
type DepartmentRepo struct{ *BaseRepo[model.Department] }

func NewDepartmentRepo(db *gorm.DB) *DepartmentRepo {
	return &DepartmentRepo{NewBaseRepo[model.Department](db, "department")}
}

// EmployeeRepo
type EmployeeRepo struct{ *BaseRepo[model.Employee] }

func NewEmployeeRepo(db *gorm.DB) *EmployeeRepo {
	return &EmployeeRepo{NewBaseRepo[model.Employee](db, "employee")}
}

// SysUserRepo
type SysUserRepo struct{ *BaseRepo[model.SysUser] }

func NewSysUserRepo(db *gorm.DB) *SysUserRepo {
	return &SysUserRepo{NewBaseRepo[model.SysUser](db, "sys_user")}
}

// RegionRepo
type RegionRepo struct{ *BaseRepo[model.Region] }

func NewRegionRepo(db *gorm.DB) *RegionRepo {
	return &RegionRepo{NewBaseRepo[model.Region](db, "region")}
}
