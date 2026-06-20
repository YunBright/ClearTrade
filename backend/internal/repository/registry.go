// Package repository 集中所有数据访问对象（每个实体一个）
package repository

import "gorm.io/gorm"

// Registry 聚合所有 repo 实例
type Registry struct {
	Branch         *BranchRepo
	Department     *DepartmentRepo
	Employee       *EmployeeRepo
	SysUser        *SysUserRepo
	Region         *RegionRepo
	ProductCategory *ProductCategoryRepo
	Unit           *UnitRepo
	Warehouse      *WarehouseRepo
	Product        *ProductRepo
	ProductUnit    *ProductUnitRepo
	Customer       *CustomerRepo
	Supplier       *SupplierRepo
	StockBalance   *StockBalanceRepo
	StockMovement  *StockMovementRepo
	DocHeader      *DocHeaderRepo
	DocLine        *DocLineRepo
	Receipt        *ReceiptRepo
	Payment        *PaymentRepo
	ArLedger       *ArLedgerRepo
	ApLedger       *ApLedgerRepo
	SysAccount     *SysAccountRepo
	SysOption      *SysOptionRepo
	SysNumberRule  *SysNumberRuleRepo
	SysPeriod      *SysPeriodRepo
	PromptSet      *PromptSetRepo
}

// NewRegistry 构造 Registry
func NewRegistry(db *gorm.DB) *Registry {
	return &Registry{
		Branch:          NewBranchRepo(db),
		Department:      NewDepartmentRepo(db),
		Employee:        NewEmployeeRepo(db),
		SysUser:         NewSysUserRepo(db),
		Region:          NewRegionRepo(db),
		ProductCategory: NewProductCategoryRepo(db),
		Unit:            NewUnitRepo(db),
		Warehouse:       NewWarehouseRepo(db),
		Product:         NewProductRepo(db),
		ProductUnit:     NewProductUnitRepo(db),
		Customer:        NewCustomerRepo(db),
		Supplier:        NewSupplierRepo(db),
		StockBalance:    NewStockBalanceRepo(db),
		StockMovement:   NewStockMovementRepo(db),
		DocHeader:       NewDocHeaderRepo(db),
		DocLine:         NewDocLineRepo(db),
		Receipt:         NewReceiptRepo(db),
		Payment:         NewPaymentRepo(db),
		ArLedger:        NewArLedgerRepo(db),
		ApLedger:        NewApLedgerRepo(db),
		SysAccount:      NewSysAccountRepo(db),
		SysOption:       NewSysOptionRepo(db),
		SysNumberRule:   NewSysNumberRuleRepo(db),
		SysPeriod:       NewSysPeriodRepo(db),
		PromptSet:       NewPromptSetRepo(db),
	}
}
