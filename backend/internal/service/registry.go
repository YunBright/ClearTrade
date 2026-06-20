// Package service 业务服务层
package service

import (
	"github.com/YunBright/ClearTrade/backend/internal/auth"
	"github.com/YunBright/ClearTrade/backend/internal/repository"
	"gorm.io/gorm"
)

// Registry 聚合所有 service 实例
type Registry struct {
	DB       *gorm.DB
	Repos    *repository.Registry
	JWT      *auth.Manager
	Auth     *AuthService
	Branch   *BranchService
	Employee *EmployeeService
	Region   *RegionService
	Category *ProductCategoryService
	Unit     *UnitService
	Warehouse *WarehouseService
	Product  *ProductService
	Customer *CustomerService
	Supplier *SupplierService
	Doc      *DocService
	Payment  *PaymentService
	Receipt  *ReceiptService
	Report   *ReportService
	PromptSet *PromptSetService
}

// NewRegistry 构造 Registry
func NewRegistry(db *gorm.DB, repos *repository.Registry, jwt *auth.Manager) *Registry {
	return &Registry{
		DB:        db,
		Repos:     repos,
		JWT:       jwt,
		Auth:      NewAuthService(db, repos, jwt),
		Branch:    NewBranchService(repos.Branch),
		Employee:  NewEmployeeService(repos.Employee, repos.SysUser),
		Region:    NewRegionService(repos.Region),
		Category:  NewProductCategoryService(repos.ProductCategory),
		Unit:      NewUnitService(repos.Unit),
		Warehouse: NewWarehouseService(repos.Warehouse),
		Product:   NewProductService(repos.Product, repos.ProductUnit),
		Customer:  NewCustomerService(repos.Customer),
		Supplier:  NewSupplierService(repos.Supplier),
		Doc:       NewDocService(db, repos, jwt),
		Payment:   NewPaymentService(db, repos),
		Receipt:   NewReceiptService(db, repos),
		Report:    NewReportService(db, repos),
		PromptSet: NewPromptSetService(repos.PromptSet),
	}
}
