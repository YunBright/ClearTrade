// Package handler 集中所有 HTTP handler
package handler

import (
	"github.com/YunBright/ClearTrade/backend/internal/auth"
	"github.com/YunBright/ClearTrade/backend/internal/service"
)

// Registry 聚合所有 handler 实例
type Registry struct {
	Health   *HealthHandler
	Auth     *AuthHandler
	Branch   *BranchHandler
	Employee *EmployeeHandler
	Region   *RegionHandler
	Category *ProductCategoryHandler
	Unit     *UnitHandler
	Warehouse *WarehouseHandler
	Product  *ProductHandler
	Customer *CustomerHandler
	Supplier *SupplierHandler
	Doc      *DocHandler
	Receipt  *ReceiptHandler
	Payment  *PaymentHandler
	Ledger   *LedgerHandler
	Report   *ReportHandler
	PromptSet *PromptSetHandler
}

// New 构造 Registry（New 是被 main.go 间接调用的入口符号）
func New(svcs *service.Registry, jwt *auth.Manager) *Registry {
	return &Registry{
		Health:    NewHealthHandler(),
		Auth:      NewAuthHandler(svcs.Auth),
		Branch:    NewBranchHandler(svcs.Branch),
		Employee:  NewEmployeeHandler(svcs.Employee),
		Region:    NewRegionHandler(svcs.Region),
		Category:  NewProductCategoryHandler(svcs.Category),
		Unit:      NewUnitHandler(svcs.Unit),
		Warehouse: NewWarehouseHandler(svcs.Warehouse),
		Product:   NewProductHandler(svcs.Product),
		Customer:  NewCustomerHandler(svcs.Customer),
		Supplier:  NewSupplierHandler(svcs.Supplier),
		Doc:       NewDocHandler(svcs.Doc),
		Receipt:   NewReceiptHandler(svcs.Receipt),
		Payment:   NewPaymentHandler(svcs.Payment),
		Ledger:    NewLedgerHandler(svcs.Receipt, svcs.Payment, svcs.Repos),
		Report:    NewReportHandler(svcs.Report),
		PromptSet: NewPromptSetHandler(svcs.PromptSet),
	}
}
