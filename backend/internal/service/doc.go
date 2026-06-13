package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/YunBright/ClearTrade/backend/internal/auth"
	"github.com/YunBright/ClearTrade/backend/internal/errs"
	"github.com/YunBright/ClearTrade/backend/internal/model"
	"github.com/YunBright/ClearTrade/backend/internal/numrule"
	"github.com/YunBright/ClearTrade/backend/internal/repository"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// DocService 单据服务
type DocService struct {
	db        *gorm.DB
	repos     *repository.Registry
	num       *numrule.Allocator
	jwt       *auth.Manager
}

// CreateDocReq 创建单据请求
type CreateDocReq struct {
	DocType   string             `json:"doc_type" binding:"required"` // PO/CT/SO/ST/CS
	Header    DocHeaderReq       `json:"header" binding:"required"`
	Lines     []DocLineReq       `json:"lines" binding:"required,min=1"`
}

type DocHeaderReq struct {
	BranchID         *int64     `json:"branch_id"`
	WarehouseID      *int64     `json:"warehouse_id"`
	PartyType        string     `json:"party_type" binding:"required"` // CUSTOMER/SUPPLIER
	PartyID          int64      `json:"party_id" binding:"required"`
	InvoiceType      string     `json:"invoice_type"`
	ContactPerson    string     `json:"contact_person"`
	Phone            string     `json:"phone"`
	Fax              string     `json:"fax"`
	DeliveryAddr     string     `json:"delivery_addr"`
	DocDiscount      *decimal.Decimal `json:"doc_discount"`
	TicketNo         string     `json:"ticket_no"`
	PaymentTermDays  *int       `json:"payment_term_days"`
	PaymentDueDate   *time.Time `json:"payment_due_date"`
	RefundType       string     `json:"refund_type"`
	PaymentMethod    string     `json:"payment_method"`
	PaymentAccount   string     `json:"payment_account"`
	SourceDocID      *int64     `json:"source_doc_id"`
	DepartmentID     *int64     `json:"department_id"`
	SalesmanID       *int64     `json:"salesman_id"`
	Summary          string     `json:"summary"`
}

type DocLineReq struct {
	LineNo         int                `json:"line_no"`
	ProductID      int64              `json:"product_id" binding:"required"`
	UnitID         *int64             `json:"unit_id"`
	Quantity       decimal.Decimal    `json:"quantity" binding:"required"`
	OriginalPrice  decimal.Decimal    `json:"original_price"`
	DiscountRate   *decimal.Decimal   `json:"discount_rate"`
	TaxRate        *decimal.Decimal   `json:"tax_rate"`
	IsGift         bool               `json:"is_gift"`
	BatchNo        string             `json:"batch_no"`
	ProductionDate *time.Time         `json:"production_date"`
	ExpireDate     *time.Time         `json:"expire_date"`
	IsReturn       bool               `json:"is_return"`
	ReturnReason   string             `json:"return_reason"`
	Remark         string             `json:"remark"`
	SourceLineID   *int64             `json:"source_line_id"`
}

func NewDocService(db *gorm.DB, repos *repository.Registry, jwt *auth.Manager) *DocService {
	return &DocService{
		db: db, repos: repos,
		num: numrule.New(db), jwt: jwt,
	}
}

// CreateAndPost 创建并过账（一步到位）
func (s *DocService) CreateAndPost(ctx context.Context, req CreateDocReq, operatorID int64) (*model.DocHeader, []model.DocLine, error) {
	if err := s.validateDocType(req.DocType); err != nil {
		return nil, nil, err
	}
	if len(req.Lines) == 0 {
		return nil, nil, errs.New("INVALID_INPUT", "至少需要 1 条明细", 400)
	}

	// 期间校验
	period, err := s.repos.SysPeriod.Current(ctx)
	if err != nil {
		return nil, nil, errs.Wrap(errs.ErrInternal.Code, "查询当前期间失败", 500, err)
	}
	if period.IsClosed {
		return nil, nil, errs.ErrPeriodClosed
	}

	bizDate := time.Now()
	if !req.Header.WarehouseIDProvided() && req.DocType != "ST" {
		// 仓库必填
	}

	// 取对方单位名称（冗余）
	partyName, err := s.resolvePartyName(ctx, req.Header.PartyType, req.Header.PartyID)
	if err != nil {
		return nil, nil, errs.New("INVALID_PARTY", "往来单位不存在或已停用", 400)
	}

	// 分配单号
	docNo, err := s.num.NextDocNo(ctx, req.DocType, req.Header.BranchID, bizDate)
	if err != nil {
		return nil, nil, errs.Wrap(errs.ErrInternal.Code, "生成单号失败", 500, err)
	}

	// 整单折扣
	docDiscount := decimal.NewFromInt(100)
	if req.Header.DocDiscount != nil && !req.Header.DocDiscount.IsZero() {
		docDiscount = *req.Header.DocDiscount
	}

	// 准备 header
	hdr := &model.DocHeader{
		DocType:          req.DocType,
		DocNo:            docNo,
		BizDate:          bizDate,
		AccountingPeriod: period.Period,
		BranchID:         req.Header.BranchID,
		WarehouseID:      req.Header.WarehouseID,
		PartyType:        req.Header.PartyType,
		PartyID:          req.Header.PartyID,
		PartyName:        partyName,
		InvoiceType:      strDefault(req.Header.InvoiceType, "收据"),
		ContactPerson:    req.Header.ContactPerson,
		Phone:            req.Header.Phone,
		Fax:              req.Header.Fax,
		DeliveryAddr:     req.Header.DeliveryAddr,
		DocDiscount:      docDiscount,
		TicketNo:         req.Header.TicketNo,
		PaymentTermDays:  req.Header.PaymentTermDays,
		PaymentDueDate:   req.Header.PaymentDueDate,
		RefundType:       req.Header.RefundType,
		PaymentMethod:    req.Header.PaymentMethod,
		PaymentAccount:   req.Header.PaymentAccount,
		SourceDocID:      req.Header.SourceDocID,
		DepartmentID:     req.Header.DepartmentID,
		SalesmanID:       req.Header.SalesmanID,
		OperatorID:       &operatorID,
		Summary:          req.Header.Summary,
		Status:           "DRAFT",
	}

	// 准备 lines + 服务端重算
	lines := make([]model.DocLine, 0, len(req.Lines))
	var totalQty, totalAmt, totalTax decimal.Decimal
	for i, lr := range req.Lines {
		if lr.Quantity.IsZero() || lr.Quantity.IsNegative() {
			return nil, nil, errs.New("INVALID_QTY", "第 " + strconv.Itoa(i+1) + " 行数量必须为正", 400)
		}
		// 拉商品档案（用于冗余字段）
		var p model.Product
		if err := s.db.WithContext(ctx).Table("product").Where("id = ?", lr.ProductID).First(&p).Error; err != nil {
			return nil, nil, errs.New("INVALID_PRODUCT", "第 "+strconv.Itoa(i+1)+" 行商品不存在", 400)
		}

		// 折扣率
		disc := decimal.NewFromInt(100)
		if lr.DiscountRate != nil && !lr.DiscountRate.IsZero() {
			disc = *lr.DiscountRate
		}
		if disc.LessThan(decimal.Zero) || disc.GreaterThan(decimal.NewFromInt(100)) {
			return nil, nil, errs.ErrInvalidDiscount
		}
		taxR := decimal.Zero
		if lr.TaxRate != nil {
			taxR = *lr.TaxRate
		}
		// 服务端重算
		unitPrice := lr.OriginalPrice.Mul(disc).Div(decimal.NewFromInt(100)).Round(4)
		if lr.IsGift {
			unitPrice = decimal.Zero
		}
		amount := unitPrice.Mul(lr.Quantity).Round(2)
		taxAmount := amount.Mul(taxR).Div(decimal.NewFromInt(100)).Round(2)
		amountWithTax := amount.Add(taxAmount)

		// 单位名称(冗余)+ 折算 base_quantity
		var unitName string
		baseQty := lr.Quantity
		if lr.UnitID != nil && *lr.UnitID != p.BaseUnitID {
			// 非基本单位:查 product_unit.conversion
			pu, perr := s.repos.ProductUnit.GetByProductAndUnit(ctx, lr.ProductID, *lr.UnitID)
			if perr != nil {
				return nil, nil, errs.Wrap(errs.ErrInternal.Code, "查询商品单位失败", 500, perr)
			}
			if pu == nil {
				return nil, nil, errs.New("INVALID_UNIT",
					"第 "+strconv.Itoa(i+1)+" 行: 商品 "+p.Code+" 未配置该单位的换算率", 400)
			}
			if !pu.Conversion.IsPositive() {
				return nil, nil, errs.New("INVALID_UNIT",
					"第 "+strconv.Itoa(i+1)+" 行: 该单位换算率非法", 400)
			}
			baseQty = lr.Quantity.Mul(pu.Conversion)
		}
		if lr.UnitID != nil {
			s.db.WithContext(ctx).Table("unit").Select("name").Where("id = ?", *lr.UnitID).Scan(&unitName)
		}

		lineNo := i + 1
		if lr.LineNo > 0 {
			lineNo = lr.LineNo
		}
		ln := model.DocLine{
			LineNo:         lineNo,
			ProductID:      lr.ProductID,
			ProductCode:    p.Code,
			ProductName:    p.Name,
			Spec:           p.Spec,
			UnitID:         lr.UnitID,
			UnitName:       unitName,
			Quantity:       lr.Quantity,
			BaseQuantity:   baseQty,
			OriginalPrice:  lr.OriginalPrice,
			DiscountRate:   disc,
			UnitPrice:      unitPrice,
			Amount:         amount,
			TaxRate:        taxR,
			TaxAmount:      taxAmount,
			AmountWithTax:  amountWithTax,
			IsGift:         lr.IsGift,
			BatchNo:        lr.BatchNo,
			ProductionDate: lr.ProductionDate,
			ExpireDate:     lr.ExpireDate,
			IsReturn:       lr.IsReturn,
			ReturnReason:   lr.ReturnReason,
			Remark:         lr.Remark,
			SourceLineID:   lr.SourceLineID,
		}
		lines = append(lines, ln)
		totalQty = totalQty.Add(lr.Quantity)
		totalAmt = totalAmt.Add(amount)
		totalTax = totalTax.Add(taxAmount)
	}

	// 整单折扣
	finalAmt := totalAmt.Mul(docDiscount).Div(decimal.NewFromInt(100)).Round(2)
	finalTax := totalTax.Mul(docDiscount).Div(decimal.NewFromInt(100)).Round(2)
	finalWithTax := finalAmt.Add(finalTax)

	hdr.TotalQty = totalQty
	hdr.TotalAmount = totalAmt
	hdr.TotalTax = finalTax
	hdr.FinalAmount = finalWithTax

	// SO 信用额度检查
	if req.DocType == "SO" {
		if err := s.checkCredit(ctx, req.Header.PartyID, finalWithTax); err != nil {
			return nil, nil, err
		}
	}

	// 开事务：插入 header + lines + 调过账函数
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Table("doc_header").Create(hdr).Error; err != nil {
			return errs.Wrap(errs.ErrInternal.Code, "保存单据失败", 500, err)
		}
		for i := range lines {
			lines[i].DocID = hdr.ID
			if err := tx.Table("doc_line").Create(&lines[i]).Error; err != nil {
				return errs.Wrap(errs.ErrInternal.Code, "保存明细失败", 500, err)
			}
		}

		// 调过账函数
		var postFn string
		switch req.DocType {
		case "PO":
			postFn = "fn_post_purchase_in"
		case "CS", "SO":
			postFn = "fn_post_sale_out"
		case "CT":
			postFn = "fn_post_purchase_return"
		case "ST":
			postFn = "fn_post_sale_return"
		}
		if postFn == "" {
			return errs.New("UNSUPPORTED_TYPE", "不支持的单据类型", 400)
		}
		if err := tx.Exec(fmt.Sprintf("SELECT %s(?)", postFn), hdr.ID).Error; err != nil {
			return errs.Wrap("POSTING_FAILED", "过账失败: "+err.Error(), 422, err)
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}

	return hdr, lines, nil
}

// Post 已保存（DRAFT）的单据过账
func (s *DocService) Post(ctx context.Context, docID int64) error {
	var h model.DocHeader
	if err := s.db.WithContext(ctx).Table("doc_header").Where("id = ?", docID).First(&h).Error; err != nil {
		return errs.ErrNotFound
	}
	if h.Status == "POSTED" {
		return errs.ErrAlreadyPosted
	}
	if h.Status == "VOID" {
		return errs.ErrAlreadyVoided
	}

	// 期间校验
	period, err := s.repos.SysPeriod.Current(ctx)
	if err != nil {
		return errs.Wrap(errs.ErrInternal.Code, "查询当前期间失败", 500, err)
	}
	if period.IsClosed {
		return errs.ErrPeriodClosed
	}

	var postFn string
	switch h.DocType {
	case "PO":
		postFn = "fn_post_purchase_in"
	case "CS", "SO":
		postFn = "fn_post_sale_out"
	case "CT":
		postFn = "fn_post_purchase_return"
	case "ST":
		postFn = "fn_post_sale_return"
	default:
		return errs.New("UNSUPPORTED_TYPE", "不支持的单据类型", 400)
	}

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(fmt.Sprintf("SELECT %s(?)", postFn), docID).Error; err != nil {
			return errs.Wrap("POSTING_FAILED", "过账失败: "+err.Error(), 422, err)
		}
		return nil
	})
}

// Void 作废单据
func (s *DocService) Void(ctx context.Context, docID int64) error {
	var h model.DocHeader
	if err := s.db.WithContext(ctx).Table("doc_header").Where("id = ?", docID).First(&h).Error; err != nil {
		return errs.ErrNotFound
	}
	if h.Status == "VOID" {
		return errs.ErrAlreadyVoided
	}
	if h.Status == "POSTED" {
		return errs.New("POSTED_CANNOT_VOID", "已过账单据不能直接作废，请通过反向单据调整", 422)
	}
	return s.db.WithContext(ctx).Table("doc_header").
		Where("id = ?", docID).
		Updates(map[string]interface{}{"status": "VOID", "version": gorm.Expr("version+1")}).Error
}

// Get 详情
func (s *DocService) Get(ctx context.Context, id int64) (*model.DocHeader, []model.DocLine, error) {
	return s.repos.DocHeader.GetWithLines(ctx, id)
}

// ListFilter 包装
type ListFilter = repository.DocFilter

// List 列表
func (s *DocService) List(ctx context.Context, f repository.DocFilter) ([]model.DocHeader, int64, error) {
	return s.repos.DocHeader.List(ctx, f)
}

// ListByParty 某往来单位的所有单据
func (s *DocService) ListByParty(ctx context.Context, partyType string, partyID int64) ([]model.DocHeader, error) {
	return s.repos.DocHeader.ListByParty(ctx, partyType, partyID, 100)
}

// Options 给其他模块引用单据（轻量）
func (s *DocService) Options(ctx context.Context, docType string) ([]model.DocHeader, error) {
	ds, _, err := s.repos.DocHeader.List(ctx, repository.DocFilter{DocType: docType, Status: "POSTED", Page: 1, Size: 50})
	return ds, err
}

// ====== 私有 ======

func (s *DocService) validateDocType(t string) error {
	switch t {
	case "PO", "CT", "SO", "ST", "CS":
		return nil
	}
	return errs.New("INVALID_DOC_TYPE", "单据类型必须是 PO/CT/SO/ST/CS", 400)
}

func (s *DocService) resolvePartyName(ctx context.Context, partyType string, partyID int64) (string, error) {
	if partyType == "CUSTOMER" {
		var c model.Customer
		if err := s.db.WithContext(ctx).Table("customer").Where("id = ? AND enabled = ?", partyID, true).First(&c).Error; err != nil {
			return "", err
		}
		return c.Name, nil
	}
	if partyType == "SUPPLIER" {
		var sp model.Supplier
		if err := s.db.WithContext(ctx).Table("supplier").Where("id = ? AND enabled = ?", partyID, true).First(&sp).Error; err != nil {
			return "", err
		}
		return sp.Name, nil
	}
	return "", errors.New("invalid party type")
}

func (s *DocService) checkCredit(ctx context.Context, customerID int64, thisAmount decimal.Decimal) error {
	opts, _ := s.repos.SysOption.AllOptions(ctx)
	if v, ok := opts["BLOCK_CREDIT_EXCEED"]; ok && v == "false" {
		// 仅警告
		return nil
	}
	var c model.Customer
	if err := s.db.WithContext(ctx).Table("customer").Where("id = ?", customerID).First(&c).Error; err != nil {
		return nil
	}
	var bal decimal.Decimal
	row := s.db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(debit_amount - credit_amount), 0)
		FROM ar_ledger WHERE customer_id = ?`, customerID).Row()
	_ = row.Scan(&bal)

	if bal.Add(thisAmount).GreaterThan(c.CreditLimit) {
		return errs.ErrCreditExceeded
	}
	return nil
}

func strDefault(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

// _ 抑制未使用
var _ = gorm.ErrRecordNotFound

// 补充 DocHeaderReq 工具方法
func (h *DocHeaderReq) WarehouseIDProvided() bool { return h.WarehouseID != nil }
