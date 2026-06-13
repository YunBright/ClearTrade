package repository

import (
	"github.com/YunBright/ClearTrade/backend/internal/model"
	"gorm.io/gorm"
)

// CustomerRepo
type CustomerRepo struct{ *BaseRepo[model.Customer] }

func NewCustomerRepo(db *gorm.DB) *CustomerRepo {
	return &CustomerRepo{NewBaseRepo[model.Customer](db, "customer")}
}

// SupplierRepo
type SupplierRepo struct{ *BaseRepo[model.Supplier] }

func NewSupplierRepo(db *gorm.DB) *SupplierRepo {
	return &SupplierRepo{NewBaseRepo[model.Supplier](db, "supplier")}
}
