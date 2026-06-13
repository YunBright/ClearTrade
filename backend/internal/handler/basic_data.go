package handler

import (
	"strconv"

	"github.com/YunBright/ClearTrade/backend/internal/errs"
	"github.com/YunBright/ClearTrade/backend/internal/model"
	"github.com/YunBright/ClearTrade/backend/internal/repository"
	"github.com/YunBright/ClearTrade/backend/internal/service"
	"github.com/gin-gonic/gin"
)

// 通用 list/get/create/update/delete 助手

// parseID 把路径参数 :id 解析为 int64
func parseID(c *gin.Context) (int64, error) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return 0, errs.New("INVALID_INPUT", "无效的 id", 400)
	}
	return id, nil
}

// buildListFilter 解析通用查询参数
func buildListFilter(c *gin.Context) repository.ListFilter {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	kw := c.Query("q")
	enabledStr := c.Query("enabled")
	f := repository.ListFilter{
		Keyword: kw,
		Page:    page,
		Size:    size,
		OrderBy: c.DefaultQuery("order", "id ASC"),
	}
	if enabledStr == "true" {
		v := true
		f.Enabled = &v
	} else if enabledStr == "false" {
		v := false
		f.Enabled = &v
	}
	return f
}

// =================== Branch ===================

type BranchHandler struct{ svc *service.BranchService }

func NewBranchHandler(svc *service.BranchService) *BranchHandler { return &BranchHandler{svc: svc} }

func (h *BranchHandler) List(c *gin.Context) {
	items, total, err := h.svc.List(c.Request.Context(), buildListFilter(c))
	if err != nil {
		Fail(c, err)
		return
	}
	OKPage(c, items, total, 1, 20)
}
func (h *BranchHandler) Options(c *gin.Context) {
	opts, err := h.svc.Options(c.Request.Context())
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, opts)
}
func (h *BranchHandler) Get(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		Fail(c, err)
		return
	}
	m, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, m)
}
func (h *BranchHandler) Create(c *gin.Context) {
	var m model.Branch
	if err := c.ShouldBindJSON(&m); err != nil {
		Fail(c, errs.Wrap(errs.ErrInvalidInput.Code, "请求体无效", 400, err))
		return
	}
	if err := h.svc.Create(c.Request.Context(), &m); err != nil {
		Fail(c, err)
		return
	}
	OK(c, m)
}
func (h *BranchHandler) Update(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		Fail(c, err)
		return
	}
	var m model.Branch
	if err := c.ShouldBindJSON(&m); err != nil {
		Fail(c, errs.Wrap(errs.ErrInvalidInput.Code, "请求体无效", 400, err))
		return
	}
	if err := h.svc.Update(c.Request.Context(), id, &m); err != nil {
		Fail(c, err)
		return
	}
	OK(c, m)
}
func (h *BranchHandler) Delete(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		Fail(c, err)
		return
	}
	if err := h.svc.SoftDelete(c.Request.Context(), id); err != nil {
		Fail(c, err)
		return
	}
	OK(c, gin.H{"id": id})
}

// =================== Region ===================

type RegionHandler struct{ svc *service.RegionService }

func NewRegionHandler(svc *service.RegionService) *RegionHandler { return &RegionHandler{svc: svc} }

func (h *RegionHandler) List(c *gin.Context) {
	items, total, err := h.svc.List(c.Request.Context(), buildListFilter(c))
	if err != nil {
		Fail(c, err)
		return
	}
	OKPage(c, items, total, 1, 20)
}
func (h *RegionHandler) Options(c *gin.Context) {
	opts, _ := h.svc.Options(c.Request.Context())
	OK(c, opts)
}
func (h *RegionHandler) Tree(c *gin.Context) {
	tree, err := h.svc.Tree(c.Request.Context())
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, tree)
}
func (h *RegionHandler) Get(c *gin.Context) {
	id, _ := parseID(c)
	m, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, m)
}
func (h *RegionHandler) Create(c *gin.Context) {
	var m model.Region
	if err := c.ShouldBindJSON(&m); err != nil {
		Fail(c, errs.Wrap(errs.ErrInvalidInput.Code, "请求体无效", 400, err))
		return
	}
	if err := h.svc.Create(c.Request.Context(), &m); err != nil {
		Fail(c, err)
		return
	}
	OK(c, m)
}
func (h *RegionHandler) Update(c *gin.Context) {
	id, _ := parseID(c)
	var m model.Region
	if err := c.ShouldBindJSON(&m); err != nil {
		Fail(c, errs.Wrap(errs.ErrInvalidInput.Code, "请求体无效", 400, err))
		return
	}
	if err := h.svc.Update(c.Request.Context(), id, &m); err != nil {
		Fail(c, err)
		return
	}
	OK(c, m)
}
func (h *RegionHandler) Delete(c *gin.Context) {
	id, _ := parseID(c)
	if err := h.svc.SoftDelete(c.Request.Context(), id); err != nil {
		Fail(c, err)
		return
	}
	OK(c, gin.H{"id": id})
}

// =================== Employee ===================

type EmployeeHandler struct{ svc *service.EmployeeService }

func NewEmployeeHandler(svc *service.EmployeeService) *EmployeeHandler { return &EmployeeHandler{svc: svc} }

func (h *EmployeeHandler) List(c *gin.Context) {
	items, total, err := h.svc.List(c.Request.Context(), buildListFilter(c))
	if err != nil {
		Fail(c, err)
		return
	}
	OKPage(c, items, total, 1, 20)
}
func (h *EmployeeHandler) Options(c *gin.Context) {
	opts, _ := h.svc.Options(c.Request.Context())
	OK(c, opts)
}
func (h *EmployeeHandler) Get(c *gin.Context) {
	id, _ := parseID(c)
	m, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, m)
}
func (h *EmployeeHandler) Create(c *gin.Context) {
	var body struct {
		Employee model.Employee `json:"employee"`
		Password string         `json:"password"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		Fail(c, errs.Wrap(errs.ErrInvalidInput.Code, "请求体无效", 400, err))
		return
	}
	if err := h.svc.Create(c.Request.Context(), &body.Employee, body.Password); err != nil {
		Fail(c, err)
		return
	}
	OK(c, body.Employee)
}
func (h *EmployeeHandler) Update(c *gin.Context) {
	id, _ := parseID(c)
	var m model.Employee
	if err := c.ShouldBindJSON(&m); err != nil {
		Fail(c, errs.Wrap(errs.ErrInvalidInput.Code, "请求体无效", 400, err))
		return
	}
	if err := h.svc.Update(c.Request.Context(), id, &m); err != nil {
		Fail(c, err)
		return
	}
	OK(c, m)
}
func (h *EmployeeHandler) Delete(c *gin.Context) {
	id, _ := parseID(c)
	if err := h.svc.SoftDelete(c.Request.Context(), id); err != nil {
		Fail(c, err)
		return
	}
	OK(c, gin.H{"id": id})
}

// =================== ProductCategory ===================

type ProductCategoryHandler struct{ svc *service.ProductCategoryService }

func NewProductCategoryHandler(svc *service.ProductCategoryService) *ProductCategoryHandler {
	return &ProductCategoryHandler{svc: svc}
}

func (h *ProductCategoryHandler) List(c *gin.Context) {
	items, total, _ := h.svc.List(c.Request.Context(), buildListFilter(c))
	OKPage(c, items, total, 1, 20)
}
func (h *ProductCategoryHandler) Options(c *gin.Context) {
	opts, _ := h.svc.Options(c.Request.Context())
	OK(c, opts)
}
func (h *ProductCategoryHandler) Tree(c *gin.Context) {
	tree, _ := h.svc.Tree(c.Request.Context())
	OK(c, tree)
}
func (h *ProductCategoryHandler) Get(c *gin.Context) {
	id, _ := parseID(c)
	m, _ := h.svc.GetByID(c.Request.Context(), id)
	OK(c, m)
}
func (h *ProductCategoryHandler) Create(c *gin.Context) {
	var m model.ProductCategory
	if err := c.ShouldBindJSON(&m); err != nil {
		Fail(c, errs.Wrap(errs.ErrInvalidInput.Code, "请求体无效", 400, err))
		return
	}
	if err := h.svc.Create(c.Request.Context(), &m); err != nil {
		Fail(c, err)
		return
	}
	OK(c, m)
}
func (h *ProductCategoryHandler) Update(c *gin.Context) {
	id, _ := parseID(c)
	var m model.ProductCategory
	if err := c.ShouldBindJSON(&m); err != nil {
		Fail(c, errs.Wrap(errs.ErrInvalidInput.Code, "请求体无效", 400, err))
		return
	}
	if err := h.svc.Update(c.Request.Context(), id, &m); err != nil {
		Fail(c, err)
		return
	}
	OK(c, m)
}
func (h *ProductCategoryHandler) Delete(c *gin.Context) {
	id, _ := parseID(c)
	_ = h.svc.SoftDelete(c.Request.Context(), id)
	OK(c, gin.H{"id": id})
}

// =================== Unit ===================

type UnitHandler struct{ svc *service.UnitService }

func NewUnitHandler(svc *service.UnitService) *UnitHandler { return &UnitHandler{svc: svc} }

func (h *UnitHandler) List(c *gin.Context) {
	items, total, _ := h.svc.List(c.Request.Context(), buildListFilter(c))
	OKPage(c, items, total, 1, 20)
}
func (h *UnitHandler) Options(c *gin.Context) {
	opts, _ := h.svc.Options(c.Request.Context())
	OK(c, opts)
}
func (h *UnitHandler) Get(c *gin.Context) {
	id, _ := parseID(c)
	m, _ := h.svc.GetByID(c.Request.Context(), id)
	OK(c, m)
}
func (h *UnitHandler) Create(c *gin.Context) {
	var m model.Unit
	if err := c.ShouldBindJSON(&m); err != nil {
		Fail(c, errs.Wrap(errs.ErrInvalidInput.Code, "请求体无效", 400, err))
		return
	}
	if err := h.svc.Create(c.Request.Context(), &m); err != nil {
		Fail(c, err)
		return
	}
	OK(c, m)
}
func (h *UnitHandler) Update(c *gin.Context) {
	id, _ := parseID(c)
	var m model.Unit
	if err := c.ShouldBindJSON(&m); err != nil {
		Fail(c, errs.Wrap(errs.ErrInvalidInput.Code, "请求体无效", 400, err))
		return
	}
	if err := h.svc.Update(c.Request.Context(), id, &m); err != nil {
		Fail(c, err)
		return
	}
	OK(c, m)
}
func (h *UnitHandler) Delete(c *gin.Context) {
	id, _ := parseID(c)
	_ = h.svc.SoftDelete(c.Request.Context(), id)
	OK(c, gin.H{"id": id})
}

// =================== Warehouse ===================

type WarehouseHandler struct{ svc *service.WarehouseService }

func NewWarehouseHandler(svc *service.WarehouseService) *WarehouseHandler { return &WarehouseHandler{svc: svc} }

func (h *WarehouseHandler) List(c *gin.Context) {
	items, total, _ := h.svc.List(c.Request.Context(), buildListFilter(c))
	OKPage(c, items, total, 1, 20)
}
func (h *WarehouseHandler) Options(c *gin.Context) {
	opts, _ := h.svc.Options(c.Request.Context())
	OK(c, opts)
}
func (h *WarehouseHandler) Get(c *gin.Context) {
	id, _ := parseID(c)
	m, _ := h.svc.GetByID(c.Request.Context(), id)
	OK(c, m)
}
func (h *WarehouseHandler) Create(c *gin.Context) {
	var m model.Warehouse
	if err := c.ShouldBindJSON(&m); err != nil {
		Fail(c, errs.Wrap(errs.ErrInvalidInput.Code, "请求体无效", 400, err))
		return
	}
	if err := h.svc.Create(c.Request.Context(), &m); err != nil {
		Fail(c, err)
		return
	}
	OK(c, m)
}
func (h *WarehouseHandler) Update(c *gin.Context) {
	id, _ := parseID(c)
	var m model.Warehouse
	if err := c.ShouldBindJSON(&m); err != nil {
		Fail(c, errs.Wrap(errs.ErrInvalidInput.Code, "请求体无效", 400, err))
		return
	}
	if err := h.svc.Update(c.Request.Context(), id, &m); err != nil {
		Fail(c, err)
		return
	}
	OK(c, m)
}
func (h *WarehouseHandler) Delete(c *gin.Context) {
	id, _ := parseID(c)
	_ = h.svc.SoftDelete(c.Request.Context(), id)
	OK(c, gin.H{"id": id})
}

// =================== Product ===================

type ProductHandler struct{ svc *service.ProductService }

func NewProductHandler(svc *service.ProductService) *ProductHandler { return &ProductHandler{svc: svc} }

func (h *ProductHandler) List(c *gin.Context) {
	items, total, _ := h.svc.List(c.Request.Context(), buildListFilter(c))
	OKPage(c, items, total, 1, 20)
}
func (h *ProductHandler) Options(c *gin.Context) {
	opts, _ := h.svc.Options(c.Request.Context())
	OK(c, opts)
}
func (h *ProductHandler) Get(c *gin.Context) {
	id, _ := parseID(c)
	m, _ := h.svc.GetByID(c.Request.Context(), id)
	OK(c, m)
}
func (h *ProductHandler) Create(c *gin.Context) {
	var m model.Product
	if err := c.ShouldBindJSON(&m); err != nil {
		Fail(c, errs.Wrap(errs.ErrInvalidInput.Code, "请求体无效", 400, err))
		return
	}
	if err := h.svc.Create(c.Request.Context(), &m); err != nil {
		Fail(c, err)
		return
	}
	OK(c, m)
}
func (h *ProductHandler) Update(c *gin.Context) {
	id, _ := parseID(c)
	var m model.Product
	if err := c.ShouldBindJSON(&m); err != nil {
		Fail(c, errs.Wrap(errs.ErrInvalidInput.Code, "请求体无效", 400, err))
		return
	}
	if err := h.svc.Update(c.Request.Context(), id, &m); err != nil {
		Fail(c, err)
		return
	}
	OK(c, m)
}
func (h *ProductHandler) Delete(c *gin.Context) {
	id, _ := parseID(c)
	_ = h.svc.SoftDelete(c.Request.Context(), id)
	OK(c, gin.H{"id": id})
}
func (h *ProductHandler) ListUnits(c *gin.Context) {
	id, _ := parseID(c)
	us, _ := h.svc.ListUnits(c.Request.Context(), id)
	OK(c, us)
}
func (h *ProductHandler) AddUnit(c *gin.Context) {
	id, _ := parseID(c)
	var pu model.ProductUnit
	if err := c.ShouldBindJSON(&pu); err != nil {
		Fail(c, errs.Wrap(errs.ErrInvalidInput.Code, "请求体无效", 400, err))
		return
	}
	if err := h.svc.AddUnit(c.Request.Context(), id, &pu); err != nil {
		Fail(c, err)
		return
	}
	OK(c, pu)
}
func (h *ProductHandler) RemoveUnit(c *gin.Context) {
	id, _ := parseID(c)
	unitID, _ := strconv.ParseInt(c.Param("unitId"), 10, 64)
	if err := h.svc.RemoveUnit(c.Request.Context(), id, unitID); err != nil {
		Fail(c, err)
		return
	}
	OK(c, gin.H{"product_id": id, "unit_id": unitID})
}
func (h *ProductHandler) ReplaceUnits(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		Fail(c, err)
		return
	}
	var list []model.ProductUnit
	if err := c.ShouldBindJSON(&list); err != nil {
		Fail(c, errs.Wrap(errs.ErrInvalidInput.Code, "请求体无效", 400, err))
		return
	}
	if err := h.svc.ReplaceUnits(c.Request.Context(), id, list); err != nil {
		Fail(c, err)
		return
	}
	OK(c, gin.H{"product_id": id, "units": list})
}

// =================== Customer ===================

type CustomerHandler struct{ svc *service.CustomerService }

func NewCustomerHandler(svc *service.CustomerService) *CustomerHandler { return &CustomerHandler{svc: svc} }

func (h *CustomerHandler) List(c *gin.Context) {
	f := buildListFilter(c)
	if f.Enabled == nil {
		// 默认仅列出启用中的客户;如需查看已禁用,前端可显式传 ?enabled=false
		v := true
		f.Enabled = &v
	}
	items, total, _ := h.svc.List(c.Request.Context(), f)
	OKPage(c, items, total, 1, 20)
}
func (h *CustomerHandler) Options(c *gin.Context) {
	opts, _ := h.svc.Options(c.Request.Context())
	OK(c, opts)
}
func (h *CustomerHandler) Get(c *gin.Context) {
	id, _ := parseID(c)
	m, _ := h.svc.GetByID(c.Request.Context(), id)
	OK(c, m)
}
func (h *CustomerHandler) Create(c *gin.Context) {
	var m model.Customer
	if err := c.ShouldBindJSON(&m); err != nil {
		Fail(c, errs.Wrap(errs.ErrInvalidInput.Code, "请求体无效", 400, err))
		return
	}
	if err := h.svc.Create(c.Request.Context(), &m); err != nil {
		Fail(c, err)
		return
	}
	OK(c, m)
}
func (h *CustomerHandler) Update(c *gin.Context) {
	id, _ := parseID(c)
	var m model.Customer
	if err := c.ShouldBindJSON(&m); err != nil {
		Fail(c, errs.Wrap(errs.ErrInvalidInput.Code, "请求体无效", 400, err))
		return
	}
	if err := h.svc.Update(c.Request.Context(), id, &m); err != nil {
		Fail(c, err)
		return
	}
	OK(c, m)
}
func (h *CustomerHandler) Delete(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		Fail(c, err)
		return
	}
	if err := h.svc.SoftDelete(c.Request.Context(), id); err != nil {
		Fail(c, err)
		return
	}
	OK(c, gin.H{"id": id})
}

// =================== Supplier ===================

type SupplierHandler struct{ svc *service.SupplierService }

func NewSupplierHandler(svc *service.SupplierService) *SupplierHandler { return &SupplierHandler{svc: svc} }

func (h *SupplierHandler) List(c *gin.Context) {
	items, total, _ := h.svc.List(c.Request.Context(), buildListFilter(c))
	OKPage(c, items, total, 1, 20)
}
func (h *SupplierHandler) Options(c *gin.Context) {
	opts, _ := h.svc.Options(c.Request.Context())
	OK(c, opts)
}
func (h *SupplierHandler) Get(c *gin.Context) {
	id, _ := parseID(c)
	m, _ := h.svc.GetByID(c.Request.Context(), id)
	OK(c, m)
}
func (h *SupplierHandler) Create(c *gin.Context) {
	var m model.Supplier
	if err := c.ShouldBindJSON(&m); err != nil {
		Fail(c, errs.Wrap(errs.ErrInvalidInput.Code, "请求体无效", 400, err))
		return
	}
	if err := h.svc.Create(c.Request.Context(), &m); err != nil {
		Fail(c, err)
		return
	}
	OK(c, m)
}
func (h *SupplierHandler) Update(c *gin.Context) {
	id, _ := parseID(c)
	var m model.Supplier
	if err := c.ShouldBindJSON(&m); err != nil {
		Fail(c, errs.Wrap(errs.ErrInvalidInput.Code, "请求体无效", 400, err))
		return
	}
	if err := h.svc.Update(c.Request.Context(), id, &m); err != nil {
		Fail(c, err)
		return
	}
	OK(c, m)
}
func (h *SupplierHandler) Delete(c *gin.Context) {
	id, _ := parseID(c)
	_ = h.svc.SoftDelete(c.Request.Context(), id)
	OK(c, gin.H{"id": id})
}
