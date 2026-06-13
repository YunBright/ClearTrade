package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/YunBright/ClearTrade/backend/internal/errs"
	"github.com/YunBright/ClearTrade/backend/internal/model"
	"github.com/YunBright/ClearTrade/backend/internal/repository"
	"gorm.io/gorm"
)

// 通用基础资料服务接口
type basicCrud[M any] interface {
	GetByID(ctx context.Context, id int64) (*M, error)
	List(ctx context.Context, f repository.ListFilter) ([]*M, int64, error)
	Options(ctx context.Context) ([]repository.Option, error)
	Create(ctx context.Context, m *M) error
	Update(ctx context.Context, id int64, updates map[string]interface{}) error
	SoftDelete(ctx context.Context, id int64) error
}

// =================== Branch ===================

type BranchService struct{ repo *repository.BranchRepo }

func NewBranchService(repo *repository.BranchRepo) *BranchService {
	return &BranchService{repo: repo}
}

func (s *BranchService) GetByID(ctx context.Context, id int64) (*model.Branch, error) {
	m, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, errs.Wrap(errs.ErrInternal.Code, "查询失败", 500, err)
	}
	if m == nil {
		return nil, errs.ErrNotFound
	}
	return m, nil
}
func (s *BranchService) List(ctx context.Context, f repository.ListFilter) ([]*model.Branch, int64, error) {
	return s.repo.List(ctx, f, "code", "name")
}
func (s *BranchService) Options(ctx context.Context) ([]repository.Option, error) {
	return s.repo.Options(ctx, "")
}
func (s *BranchService) Create(ctx context.Context, m *model.Branch) error {
	if m.Code == "" || m.Name == "" {
		return errs.ErrInvalidInput
	}
	if err := s.repo.Create(ctx, m); err != nil {
		return mapGormErr(err)
	}
	return nil
}
func (s *BranchService) Update(ctx context.Context, id int64, m *model.Branch) error {
	updates := map[string]interface{}{
		"code": m.Code, "name": m.Name, "is_head": m.IsHead,
		"address": m.Address, "phone": m.Phone, "enabled": m.Enabled,
	}
	return s.repo.Update(ctx, id, updates)
}
func (s *BranchService) SoftDelete(ctx context.Context, id int64) error {
	return s.repo.SoftDelete(ctx, id)
}

// =================== Region ===================

type RegionService struct{ repo *repository.RegionRepo }

func NewRegionService(repo *repository.RegionRepo) *RegionService {
	return &RegionService{repo: repo}
}

func (s *RegionService) GetByID(ctx context.Context, id int64) (*model.Region, error) {
	m, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, errs.Wrap(errs.ErrInternal.Code, "查询失败", 500, err)
	}
	if m == nil {
		return nil, errs.ErrNotFound
	}
	return m, nil
}
func (s *RegionService) List(ctx context.Context, f repository.ListFilter) ([]*model.Region, int64, error) {
	return s.repo.List(ctx, f, "code", "name")
}
func (s *RegionService) Options(ctx context.Context) ([]repository.Option, error) {
	return s.repo.Options(ctx, "")
}
func (s *RegionService) Tree(ctx context.Context) ([]*repository.TreeNode, error) {
	return s.repo.Tree(ctx)
}
func (s *RegionService) Create(ctx context.Context, m *model.Region) error {
	if m.Code == "" || m.Name == "" {
		return errs.ErrInvalidInput
	}
	return mapGormErr(s.repo.Create(ctx, m))
}
func (s *RegionService) Update(ctx context.Context, id int64, m *model.Region) error {
	return s.repo.Update(ctx, id, map[string]interface{}{
		"code": m.Code, "name": m.Name, "parent_id": m.ParentID,
		"level": m.Level, "enabled": m.Enabled,
	})
}
func (s *RegionService) SoftDelete(ctx context.Context, id int64) error {
	return s.repo.SoftDelete(ctx, id)
}

// =================== Employee ===================

type EmployeeService struct {
	empRepo  *repository.EmployeeRepo
	userRepo *repository.SysUserRepo
}

func NewEmployeeService(empRepo *repository.EmployeeRepo, userRepo *repository.SysUserRepo) *EmployeeService {
	return &EmployeeService{empRepo: empRepo, userRepo: userRepo}
}

func (s *EmployeeService) GetByID(ctx context.Context, id int64) (*model.Employee, error) {
	m, err := s.empRepo.GetByID(ctx, id)
	if err != nil {
		return nil, errs.Wrap(errs.ErrInternal.Code, "查询失败", 500, err)
	}
	if m == nil {
		return nil, errs.ErrNotFound
	}
	return m, nil
}
func (s *EmployeeService) List(ctx context.Context, f repository.ListFilter) ([]*model.Employee, int64, error) {
	return s.empRepo.List(ctx, f, "code", "name")
}
func (s *EmployeeService) Options(ctx context.Context) ([]repository.Option, error) {
	return s.empRepo.Options(ctx, "is_salesman = true")
}
func (s *EmployeeService) Create(ctx context.Context, m *model.Employee, password string) error {
	if m.Code == "" || m.Name == "" {
		return errs.ErrInvalidInput
	}
	return s.empRepo.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Table("employee").Create(m).Error; err != nil {
			return mapGormErr(err)
		}
		if password != "" {
			hash, err := hashPassword(password)
			if err != nil {
				return errs.Wrap(errs.ErrInternal.Code, "密码加密失败", 500, err)
			}
			if err := tx.Table("sys_user").Create(&model.SysUser{
				EmployeeID: m.ID, Username: m.Code, PasswordHash: hash, Role: "admin", Enabled: true,
			}).Error; err != nil {
				return mapGormErr(err)
			}
		}
		return nil
	})
}
func (s *EmployeeService) Update(ctx context.Context, id int64, m *model.Employee) error {
	return s.empRepo.Update(ctx, id, map[string]interface{}{
		"code": m.Code, "name": m.Name, "gender": m.Gender, "category": m.Category,
		"department_id": m.DepartmentID, "branch_id": m.BranchID,
		"is_salesman": m.IsSalesman, "mobile": m.Mobile, "enabled": m.Enabled,
	})
}
func (s *EmployeeService) SoftDelete(ctx context.Context, id int64) error {
	return s.empRepo.SoftDelete(ctx, id)
}

// =================== ProductCategory ===================

type ProductCategoryService struct{ repo *repository.ProductCategoryRepo }

func NewProductCategoryService(repo *repository.ProductCategoryRepo) *ProductCategoryService {
	return &ProductCategoryService{repo: repo}
}

func (s *ProductCategoryService) GetByID(ctx context.Context, id int64) (*model.ProductCategory, error) {
	m, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, errs.Wrap(errs.ErrInternal.Code, "查询失败", 500, err)
	}
	if m == nil {
		return nil, errs.ErrNotFound
	}
	return m, nil
}
func (s *ProductCategoryService) List(ctx context.Context, f repository.ListFilter) ([]*model.ProductCategory, int64, error) {
	return s.repo.List(ctx, f, "code", "name")
}
func (s *ProductCategoryService) Options(ctx context.Context) ([]repository.Option, error) {
	return s.repo.Options(ctx, "is_leaf = true")
}
func (s *ProductCategoryService) Tree(ctx context.Context) ([]*repository.TreeNode, error) {
	return s.repo.Tree(ctx)
}
func (s *ProductCategoryService) Create(ctx context.Context, m *model.ProductCategory) error {
	if m.Code == "" || m.Name == "" {
		return errs.ErrInvalidInput
	}
	return mapGormErr(s.repo.Create(ctx, m))
}
func (s *ProductCategoryService) Update(ctx context.Context, id int64, m *model.ProductCategory) error {
	return s.repo.Update(ctx, id, map[string]interface{}{
		"code": m.Code, "name": m.Name, "parent_id": m.ParentID,
		"is_leaf": m.IsLeaf, "enabled": m.Enabled,
	})
}
func (s *ProductCategoryService) SoftDelete(ctx context.Context, id int64) error {
	return s.repo.SoftDelete(ctx, id)
}

// =================== Unit ===================

type UnitService struct{ repo *repository.UnitRepo }

func NewUnitService(repo *repository.UnitRepo) *UnitService { return &UnitService{repo: repo} }

func (s *UnitService) GetByID(ctx context.Context, id int64) (*model.Unit, error) {
	m, err := s.repo.GetByID(ctx, id)
	if err != nil || m == nil {
		if m == nil {
			return nil, errs.ErrNotFound
		}
		return nil, errs.Wrap(errs.ErrInternal.Code, "查询失败", 500, err)
	}
	return m, nil
}
func (s *UnitService) List(ctx context.Context, f repository.ListFilter) ([]*model.Unit, int64, error) {
	return s.repo.List(ctx, f, "code", "name")
}
func (s *UnitService) Options(ctx context.Context) ([]repository.Option, error) {
	return s.repo.Options(ctx, "")
}
func (s *UnitService) Create(ctx context.Context, m *model.Unit) error {
	if m.Code == "" || m.Name == "" {
		return errs.ErrInvalidInput
	}
	return mapGormErr(s.repo.Create(ctx, m))
}
func (s *UnitService) Update(ctx context.Context, id int64, m *model.Unit) error {
	return s.repo.Update(ctx, id, map[string]interface{}{"code": m.Code, "name": m.Name, "is_base": m.IsBase, "enabled": m.Enabled})
}
func (s *UnitService) SoftDelete(ctx context.Context, id int64) error {
	return s.repo.SoftDelete(ctx, id)
}

// =================== Warehouse ===================

type WarehouseService struct{ repo *repository.WarehouseRepo }

func NewWarehouseService(repo *repository.WarehouseRepo) *WarehouseService { return &WarehouseService{repo: repo} }

func (s *WarehouseService) GetByID(ctx context.Context, id int64) (*model.Warehouse, error) {
	m, err := s.repo.GetByID(ctx, id)
	if err != nil || m == nil {
		if m == nil {
			return nil, errs.ErrNotFound
		}
		return nil, errs.Wrap(errs.ErrInternal.Code, "查询失败", 500, err)
	}
	return m, nil
}
func (s *WarehouseService) List(ctx context.Context, f repository.ListFilter) ([]*model.Warehouse, int64, error) {
	return s.repo.List(ctx, f, "code", "name")
}
func (s *WarehouseService) Options(ctx context.Context) ([]repository.Option, error) {
	return s.repo.Options(ctx, "")
}
func (s *WarehouseService) Create(ctx context.Context, m *model.Warehouse) error {
	if m.Code == "" || m.Name == "" {
		return errs.ErrInvalidInput
	}
	return mapGormErr(s.repo.Create(ctx, m))
}
func (s *WarehouseService) Update(ctx context.Context, id int64, m *model.Warehouse) error {
	return s.repo.Update(ctx, id, map[string]interface{}{
		"code": m.Code, "name": m.Name, "branch_id": m.BranchID,
		"manager_id": m.ManagerID, "is_default": m.IsDefault, "enabled": m.Enabled,
	})
}
func (s *WarehouseService) SoftDelete(ctx context.Context, id int64) error {
	return s.repo.SoftDelete(ctx, id)
}

// =================== Product ===================

type ProductService struct {
	productRepo  *repository.ProductRepo
	unitLinkRepo *repository.ProductUnitRepo
}

func NewProductService(p *repository.ProductRepo, pu *repository.ProductUnitRepo) *ProductService {
	return &ProductService{productRepo: p, unitLinkRepo: pu}
}

func (s *ProductService) GetByID(ctx context.Context, id int64) (*model.Product, error) {
	m, err := s.productRepo.GetByID(ctx, id)
	if err != nil || m == nil {
		if m == nil {
			return nil, errs.ErrNotFound
		}
		return nil, errs.Wrap(errs.ErrInternal.Code, "查询失败", 500, err)
	}
	return m, nil
}
func (s *ProductService) List(ctx context.Context, f repository.ListFilter) ([]*model.Product, int64, error) {
	return s.productRepo.List(ctx, f, "code", "name")
}
func (s *ProductService) Options(ctx context.Context) ([]repository.Option, error) {
	return s.productRepo.Options(ctx, "")
}
func (s *ProductService) Create(ctx context.Context, m *model.Product) error {
	if m.Code == "" || m.Name == "" || m.CategoryID == 0 || m.BaseUnitID == 0 {
		return errs.New("INVALID_INPUT", "编码/名称/分类/基本单位必填", 400)
	}
	// 事务:商品 + 自动建一行 base product_unit
	return s.productRepo.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Table("product").Create(m).Error; err != nil {
			return mapGormErr(err)
		}
		base := model.ProductUnit{
			ProductID:  m.ID,
			UnitID:     m.BaseUnitID,
			IsBase:     true,
			Conversion: decimalOne(),
			IsDefault:  true,
		}
		if err := tx.Table("product_unit").Create(&base).Error; err != nil {
			return mapGormErr(err)
		}
		return nil
	})
}
// Update 更新商品。
// 当 base_unit_id 变化时,同步 product_units 里的基本单位行:
//   - 把 is_base=TRUE 那行的 unit_id 改成新值(换算率保持 1,不可删)
//   - 旧单位不再出现在多单位表里(若想保留,需用户手动在多单位面板再添加)
//   - 兜底:若新单位在 product_units 里已作为辅单位存在(受 (product_id, unit_id) 唯一约束
//     阻挡,无法直接改 unit_id),改为删旧 base 行,把已有那行升为 base
//   - 极端兜底:历史数据若根本没有 base 行,补建一行
func (s *ProductService) Update(ctx context.Context, id int64, m *model.Product) error {
	old, err := s.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if old == nil {
		return errs.ErrNotFound
	}

	return s.productRepo.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1) 商品主表
		if err := tx.Table("product").Where("id = ?", id).Updates(map[string]interface{}{
			"code": m.Code, "name": m.Name, "spec": m.Spec, "short_name": m.ShortName,
			"category_id": m.CategoryID, "attribute": m.Attribute, "base_unit_id": m.BaseUnitID,
			"cost_method": m.CostMethod, "batch_managed": m.BatchManaged,
			"purchase_price": m.PurchasePrice, "sale_price": m.SalePrice,
			"min_stock": m.MinStock, "max_stock": m.MaxStock, "enabled": m.Enabled, "remark": m.Remark,
		}).Error; err != nil {
			return mapGormErr(err)
		}

		// 2) base_unit_id 变了 → 同步 product_units
		if old.BaseUnitID != m.BaseUnitID && m.BaseUnitID != 0 {
			// 新单位在 product_units 里是否已存在(必然是辅单位行,因为 base 只能 1 行)
			var existing model.ProductUnit
			dupErr := tx.Table("product_unit").
				Where("product_id = ? AND unit_id = ?", id, m.BaseUnitID).
				First(&existing).Error
			if dupErr != nil && !errors.Is(dupErr, gorm.ErrRecordNotFound) {
				return mapGormErr(dupErr)
			}

			if existing.ID != 0 {
				// 新单位已是辅单位行 → 受唯一约束挡,不能直接 UPDATE unit_id
				// 做法:删旧 base 行,把现有那行升为 base(conversion=1, is_default=true)
				if err := tx.Table("product_unit").
					Where("product_id = ? AND is_base = TRUE", id).
					Delete(nil).Error; err != nil {
					return mapGormErr(err)
				}
				if err := tx.Table("product_unit").Where("id = ?", existing.ID).Updates(map[string]interface{}{
					"is_base":     true,
					"conversion":  decimalOne(),
					"is_default":  true,
				}).Error; err != nil {
					return mapGormErr(err)
				}
				return nil
			}

			// 一般情况:直接改旧 base 行的 unit_id
			res := tx.Table("product_unit").
				Where("product_id = ? AND is_base = TRUE", id).
				Update("unit_id", m.BaseUnitID)
			if res.Error != nil {
				return mapGormErr(res.Error)
			}
			if res.RowsAffected == 0 {
				// 极端兜底:历史数据没有 base 行 → 补建
				base := model.ProductUnit{
					ProductID:  id,
					UnitID:     m.BaseUnitID,
					IsBase:     true,
					Conversion: decimalOne(),
					IsDefault:  true,
				}
				if err := tx.Table("product_unit").Create(&base).Error; err != nil {
					return mapGormErr(err)
				}
			}
		}
		return nil
	})
}
func (s *ProductService) SoftDelete(ctx context.Context, id int64) error {
	return s.productRepo.SoftDelete(ctx, id)
}

func (s *ProductService) ListUnits(ctx context.Context, productID int64) ([]model.ProductUnit, error) {
	return s.unitLinkRepo.ListByProduct(ctx, productID)
}
func (s *ProductService) AddUnit(ctx context.Context, productID int64, pu *model.ProductUnit) error {
	pu.ProductID = productID
	if pu.Conversion.IsZero() {
		pu.Conversion = decimalOne()
	}
	return s.unitLinkRepo.AddUnit(ctx, pu)
}
func (s *ProductService) RemoveUnit(ctx context.Context, productID, unitID int64) error {
	return s.unitLinkRepo.RemoveUnit(ctx, productID, unitID)
}

// ReplaceUnits 批量替换某商品的全部多单位行(典型 UI: 一个表格保存全部行)
// 业务规则:
//  - list 至少 1 行
//  - 恰好 1 行 is_base=true 且 conversion=1
//  - 所有 conversion > 0
//  - (product_id, unit_id) 在 list 内不重复
//  - base 行的 unit_id 必须 = product.base_unit_id
func (s *ProductService) ReplaceUnits(ctx context.Context, productID int64, list []model.ProductUnit) error {
	// 取商品以校验 base_unit_id
	p, err := s.productRepo.GetByID(ctx, productID)
	if err != nil {
		return errs.Wrap(errs.ErrInternal.Code, "查询商品失败", 500, err)
	}
	if p == nil {
		return errs.ErrNotFound
	}
	// 提前把要校验的所有单位 ID 一次查成 id→name 映射,让
	// validateUnits 在报错时能直接告诉用户是「箱」和「瓶」不匹配,
	// 而不是 "base_unit_id=99"。一次 SELECT,IN 列表最多 ~10 个
	// 单位,代价可以忽略。
	unitIDs := make([]int64, 0, len(list)+1)
	unitIDs = append(unitIDs, p.BaseUnitID)
	for _, u := range list {
		unitIDs = append(unitIDs, u.UnitID)
	}
	unitNames, err := s.loadUnitNames(ctx, unitIDs)
	if err != nil {
		return mapGormErr(err)
	}
	if err := s.validateUnits(p, list, unitNames); err != nil {
		return err
	}
	if err := s.unitLinkRepo.ReplaceAll(ctx, productID, list); err != nil {
		return mapGormErr(err)
	}
	return nil
}

// loadUnitNames 把一组单位 ID 一次查成 id→name 映射。仅在
// validateUnits 报错时用,但仍保持一次批量查而不是 N+1。
func (s *ProductService) loadUnitNames(ctx context.Context, ids []int64) (map[int64]string, error) {
	out := make(map[int64]string, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	var rows []struct {
		ID   int64  `gorm:"column:id"`
		Name string `gorm:"column:name"`
	}
	if err := s.productRepo.DB.WithContext(ctx).
		Table("unit").
		Where("id IN ?", ids).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[r.ID] = r.Name
	}
	return out, nil
}

func (s *ProductService) validateUnits(p *model.Product, list []model.ProductUnit, unitNames map[int64]string) error {
	if len(list) == 0 {
		return errs.New("INVALID_UNIT", "至少需要 1 行单位", 400)
	}
	// 把单位 ID 渲染成可读字符串:优先用名称,缺失时回退到 id=N。
	// 这是 validateUnits 唯一会在错误消息里直接用到 unitNames 的地方。
	nameOrID := func(id int64) string {
		if n, ok := unitNames[id]; ok && n != "" {
			return "「" + n + "」"
		}
		return fmt.Sprintf("id=%d", id)
	}

	seen := make(map[int64]struct{}, len(list))
	baseCount := 0
	for i, u := range list {
		if u.UnitID == 0 {
			return errs.New("INVALID_UNIT", "第 "+strconv.Itoa(i+1)+" 行: 单位不能为空", 400)
		}
		if _, dup := seen[u.UnitID]; dup {
			return errs.New("INVALID_UNIT", "第 "+strconv.Itoa(i+1)+" 行: 单位重复", 400)
		}
		seen[u.UnitID] = struct{}{}

		if !u.Conversion.IsPositive() {
			return errs.New("INVALID_UNIT", "第 "+strconv.Itoa(i+1)+" 行: 换算率必须大于 0", 400)
		}
		if u.IsBase {
			baseCount++
			if !u.Conversion.Equal(decimalOne()) {
				return errs.New("INVALID_UNIT", "第 "+strconv.Itoa(i+1)+" 行: 基本单位的换算率必须 = 1", 400)
			}
			if u.UnitID != p.BaseUnitID {
				// 之前是 "基本单位必须与商品档案 base_unit_id 一致" —
				// 用户看不出哪个 ID 对哪个,几乎是无解的谜题。
				// 现在把两边单位都用人话+名称列出来。前端已经强制 is_base
				// 行的单位选择框只读、并且从服务端拉真实 base 行覆盖本地的
				// baseUnitId,所以走到这条分支的常见原因是:
				//  - 多用户并发:另一个会话在「商品档案」改了基本单位并已
				//    同步到 product_unit,而本会话打开模态框早于那次同步;
				//  - 直接 SQL 改过 product.base_unit_id 但没同步到 product_unit。
				// 不再引导用户"去商品档案页面改"——基本单位本来就是商品档案
				// 层的概念,模态框应该跟着它走,而不是反过来。让用户刷新重试。
				return errs.New("INVALID_UNIT",
					fmt.Sprintf(
						"第 %d 行的基本单位 %s 与商品档案的基本单位 %s 不一致。"+
							"请刷新页面后重试。",
						i+1, nameOrID(u.UnitID), nameOrID(p.BaseUnitID)),
					400)
			}
		}
	}
	if baseCount != 1 {
		return errs.New("INVALID_UNIT", "必须恰好有 1 行标记为基本单位", 400)
	}
	return nil
}

// =================== Customer ===================

type CustomerService struct{ repo *repository.CustomerRepo }

func NewCustomerService(repo *repository.CustomerRepo) *CustomerService { return &CustomerService{repo: repo} }

func (s *CustomerService) GetByID(ctx context.Context, id int64) (*model.Customer, error) {
	m, err := s.repo.GetByID(ctx, id)
	if err != nil || m == nil {
		if m == nil {
			return nil, errs.ErrNotFound
		}
		return nil, errs.Wrap(errs.ErrInternal.Code, "查询失败", 500, err)
	}
	return m, nil
}
func (s *CustomerService) List(ctx context.Context, f repository.ListFilter) ([]*model.Customer, int64, error) {
	return s.repo.List(ctx, f, "code", "name")
}
func (s *CustomerService) Options(ctx context.Context) ([]repository.Option, error) {
	return s.repo.Options(ctx, "")
}
func (s *CustomerService) Create(ctx context.Context, m *model.Customer) error {
	if m.Code == "" || m.Name == "" {
		return errs.ErrInvalidInput
	}
	return mapGormErr(s.repo.Create(ctx, m))
}
func (s *CustomerService) Update(ctx context.Context, id int64, m *model.Customer) error {
	return s.repo.Update(ctx, id, map[string]interface{}{
		"code": m.Code, "name": m.Name, "full_name": m.FullName, "unit_type": m.UnitType,
		"region_id": m.RegionID, "branch_id": m.BranchID,
		"contact_person": m.ContactPerson, "phone": m.Phone, "fax": m.Fax, "address": m.Address,
		"credit_limit": m.CreditLimit, "is_supplier": m.IsSupplier,
		"default_price_level": m.DefaultPriceLevel, "default_salesman_id": m.DefaultSalesmanID,
		"settlement_type": m.SettlementType, "tax_no": m.TaxNo, "bank_account": m.BankAccount,
		"enabled": m.Enabled,
	})
}
func (s *CustomerService) SoftDelete(ctx context.Context, id int64) error {
	return s.repo.SoftDelete(ctx, id)
}

// =================== Supplier ===================

type SupplierService struct{ repo *repository.SupplierRepo }

func NewSupplierService(repo *repository.SupplierRepo) *SupplierService { return &SupplierService{repo: repo} }

func (s *SupplierService) GetByID(ctx context.Context, id int64) (*model.Supplier, error) {
	m, err := s.repo.GetByID(ctx, id)
	if err != nil || m == nil {
		if m == nil {
			return nil, errs.ErrNotFound
		}
		return nil, errs.Wrap(errs.ErrInternal.Code, "查询失败", 500, err)
	}
	return m, nil
}
func (s *SupplierService) List(ctx context.Context, f repository.ListFilter) ([]*model.Supplier, int64, error) {
	return s.repo.List(ctx, f, "code", "name")
}
func (s *SupplierService) Options(ctx context.Context) ([]repository.Option, error) {
	return s.repo.Options(ctx, "")
}
func (s *SupplierService) Create(ctx context.Context, m *model.Supplier) error {
	if m.Code == "" || m.Name == "" {
		return errs.ErrInvalidInput
	}
	return mapGormErr(s.repo.Create(ctx, m))
}
func (s *SupplierService) Update(ctx context.Context, id int64, m *model.Supplier) error {
	return s.repo.Update(ctx, id, map[string]interface{}{
		"code": m.Code, "name": m.Name, "full_name": m.FullName, "unit_type": m.UnitType,
		"region_id": m.RegionID, "branch_id": m.BranchID,
		"contact_person": m.ContactPerson, "phone": m.Phone, "fax": m.Fax, "address": m.Address,
		"is_customer": m.IsCustomer, "default_purchaser_id": m.DefaultPurchaserID,
		"settlement_type": m.SettlementType, "tax_no": m.TaxNo, "bank_account": m.BankAccount,
		"enabled": m.Enabled,
	})
}
func (s *SupplierService) SoftDelete(ctx context.Context, id int64) error {
	return s.repo.SoftDelete(ctx, id)
}

// =================== 公共工具 ===================

func mapGormErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return errs.ErrNotFound
	}
	// 唯一键冲突
	if err.Error() != "" {
		// 简化处理：直接返回错误信息
		return errs.New("DB_ERROR", "数据库错误: "+err.Error(), 500)
	}
	return errs.Wrap(errs.ErrInternal.Code, "数据库错误", 500, err)
}
