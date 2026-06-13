package service

import (
	"context"
	"time"

	"github.com/YunBright/ClearTrade/backend/internal/errs"
	"github.com/YunBright/ClearTrade/backend/internal/model"
	"github.com/YunBright/ClearTrade/backend/internal/repository"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// ReceiptService 收款单
type ReceiptService struct {
	db    *gorm.DB
	repos *repository.Registry
}

func NewReceiptService(db *gorm.DB, repos *repository.Registry) *ReceiptService {
	return &ReceiptService{db: db, repos: repos}
}

type CreateReceiptReq struct {
	CustomerID     int64           `json:"customer_id" binding:"required"`
	BizDate        *time.Time      `json:"biz_date"`
	Amount         decimal.Decimal `json:"amount" binding:"required"`
	PaymentMethod  string          `json:"payment_method" binding:"required"`
	PaymentAccount string          `json:"payment_account"`
	SourceDocID    *int64          `json:"source_doc_id"`
	SourceDocNo    string          `json:"source_doc_no"`
	OperatorID     *int64          `json:"operator_id"`
	Summary        string          `json:"summary"`
}

func (s *ReceiptService) Create(ctx context.Context, req CreateReceiptReq) (*model.Receipt, error) {
	if req.Amount.LessThanOrEqual(decimal.Zero) {
		return nil, errs.New("INVALID_AMOUNT", "金额必须大于 0", 400)
	}
	var cust model.Customer
	if err := s.db.WithContext(ctx).Table("customer").Where("id = ?", req.CustomerID).First(&cust).Error; err != nil {
		return nil, errs.New("CUSTOMER_NOT_FOUND", "客户不存在", 400)
	}

	// 期间
	period, err := s.repos.SysPeriod.Current(ctx)
	if err != nil {
		return nil, errs.Wrap(errs.ErrInternal.Code, "查询当前期间失败", 500, err)
	}
	if period.IsClosed {
		return nil, errs.ErrPeriodClosed
	}

	bizDate := time.Now()
	if req.BizDate != nil {
		bizDate = *req.BizDate
	}

	// 收据编号（简单：SK-yyyymmdd-<seq>），这里用 receipt_id seq 简单生成
	receiptNo := generateDocNo("SK", bizDate)

	receipt := &model.Receipt{
		ReceiptNo:        receiptNo,
		BizDate:          bizDate,
		AccountingPeriod: period.Period,
		CustomerID:       req.CustomerID,
		Amount:           req.Amount,
		PaymentMethod:    req.PaymentMethod,
		PaymentAccount:   req.PaymentAccount,
		SourceDocID:      req.SourceDocID,
		SourceDocNo:      req.SourceDocNo,
		OperatorID:       req.OperatorID,
		Summary:          req.Summary,
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Table("receipt").Create(receipt).Error; err != nil {
			return errs.Wrap(errs.ErrInternal.Code, "保存收款单失败", 500, err)
		}
		// 写 ar_ledger 贷方（应收减少）
		if err := tx.Table("ar_ledger").Create(&model.ArLedger{
			CustomerID:    req.CustomerID,
			BizDate:       bizDate,
			EntryType:     "RECEIPT",
			SourceDocType: "RECEIPT",
			SourceDocID:   &receipt.ID,
			SourceDocNo:   receiptNo,
			DebitAmount:   decimal.Zero,
			CreditAmount:  req.Amount,
			Balance:       req.Amount.Neg(),
			OperatorID:    req.OperatorID,
			Remark:        req.Summary,
		}).Error; err != nil {
			return errs.Wrap(errs.ErrInternal.Code, "写应收台账失败", 500, err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return receipt, nil
}

func (s *ReceiptService) Get(ctx context.Context, id int64) (*model.Receipt, error) {
	m, err := s.repos.Receipt.GetByID(ctx, id)
	if err != nil || m == nil {
		if m == nil {
			return nil, errs.ErrNotFound
		}
		return nil, errs.Wrap(errs.ErrInternal.Code, "查询失败", 500, err)
	}
	return m, nil
}

func (s *ReceiptService) List(ctx context.Context, f repository.LedgerFilter) ([]model.Receipt, int64, error) {
	q := s.db.WithContext(ctx).Table("receipt")
	if f.CustomerID != nil {
		q = q.Where("customer_id = ?", *f.CustomerID)
	}
	if f.From != nil {
		q = q.Where("biz_date >= ?", *f.From)
	}
	if f.To != nil {
		q = q.Where("biz_date <= ?", *f.To)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if f.Page < 1 {
		f.Page = 1
	}
	if f.Size < 1 || f.Size > 200 {
		f.Size = 20
	}
	var rs []model.Receipt
	if err := q.Order("biz_date DESC, id DESC").Offset((f.Page - 1) * f.Size).Limit(f.Size).Find(&rs).Error; err != nil {
		return nil, 0, err
	}
	return rs, total, nil
}

func (s *ReceiptService) Delete(ctx context.Context, id int64) error {
	// 仅允许删除刚创建且没关联过账的；为简化直接级联删除 ledger 行
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Table("ar_ledger").Where("source_doc_type = 'RECEIPT' AND source_doc_id = ?", id).Delete(nil).Error; err != nil {
			return err
		}
		return tx.Table("receipt").Where("id = ?", id).Delete(nil).Error
	})
}

// PaymentService 付款单
type PaymentService struct {
	db    *gorm.DB
	repos *repository.Registry
}

func NewPaymentService(db *gorm.DB, repos *repository.Registry) *PaymentService {
	return &PaymentService{db: db, repos: repos}
}

type CreatePaymentReq struct {
	SupplierID     int64           `json:"supplier_id" binding:"required"`
	BizDate        *time.Time      `json:"biz_date"`
	Amount         decimal.Decimal `json:"amount" binding:"required"`
	PaymentMethod  string          `json:"payment_method" binding:"required"`
	PaymentAccount string          `json:"payment_account"`
	SourceDocID    *int64          `json:"source_doc_id"`
	SourceDocNo    string          `json:"source_doc_no"`
	OperatorID     *int64          `json:"operator_id"`
	Summary        string          `json:"summary"`
}

func (s *PaymentService) Create(ctx context.Context, req CreatePaymentReq) (*model.Payment, error) {
	if req.Amount.LessThanOrEqual(decimal.Zero) {
		return nil, errs.New("INVALID_AMOUNT", "金额必须大于 0", 400)
	}
	var sup model.Supplier
	if err := s.db.WithContext(ctx).Table("supplier").Where("id = ?", req.SupplierID).First(&sup).Error; err != nil {
		return nil, errs.New("SUPPLIER_NOT_FOUND", "供应商不存在", 400)
	}
	period, err := s.repos.SysPeriod.Current(ctx)
	if err != nil {
		return nil, errs.Wrap(errs.ErrInternal.Code, "查询当前期间失败", 500, err)
	}
	if period.IsClosed {
		return nil, errs.ErrPeriodClosed
	}
	bizDate := time.Now()
	if req.BizDate != nil {
		bizDate = *req.BizDate
	}
	paymentNo := generateDocNo("FK", bizDate)

	payment := &model.Payment{
		PaymentNo:        paymentNo,
		BizDate:          bizDate,
		AccountingPeriod: period.Period,
		SupplierID:       req.SupplierID,
		Amount:           req.Amount,
		PaymentMethod:    req.PaymentMethod,
		PaymentAccount:   req.PaymentAccount,
		SourceDocID:      req.SourceDocID,
		SourceDocNo:      req.SourceDocNo,
		OperatorID:       req.OperatorID,
		Summary:          req.Summary,
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Table("payment").Create(payment).Error; err != nil {
			return errs.Wrap(errs.ErrInternal.Code, "保存付款单失败", 500, err)
		}
		// 写 ap_ledger 借方（应付减少）
		if err := tx.Table("ap_ledger").Create(&model.ApLedger{
			SupplierID:    req.SupplierID,
			BizDate:       bizDate,
			EntryType:     "PAYMENT",
			SourceDocType: "PAYMENT",
			SourceDocID:   &payment.ID,
			SourceDocNo:   paymentNo,
			DebitAmount:   req.Amount,
			CreditAmount:  decimal.Zero,
			Balance:       req.Amount.Neg(),
			OperatorID:    req.OperatorID,
			Remark:        req.Summary,
		}).Error; err != nil {
			return errs.Wrap(errs.ErrInternal.Code, "写应付台账失败", 500, err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return payment, nil
}

func (s *PaymentService) Get(ctx context.Context, id int64) (*model.Payment, error) {
	m, err := s.repos.Payment.GetByID(ctx, id)
	if err != nil || m == nil {
		if m == nil {
			return nil, errs.ErrNotFound
		}
		return nil, errs.Wrap(errs.ErrInternal.Code, "查询失败", 500, err)
	}
	return m, nil
}

func (s *PaymentService) List(ctx context.Context, f repository.LedgerFilter) ([]model.Payment, int64, error) {
	q := s.db.WithContext(ctx).Table("payment")
	if f.SupplierID != nil {
		q = q.Where("supplier_id = ?", *f.SupplierID)
	}
	if f.From != nil {
		q = q.Where("biz_date >= ?", *f.From)
	}
	if f.To != nil {
		q = q.Where("biz_date <= ?", *f.To)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if f.Page < 1 {
		f.Page = 1
	}
	if f.Size < 1 || f.Size > 200 {
		f.Size = 20
	}
	var rs []model.Payment
	if err := q.Order("biz_date DESC, id DESC").Offset((f.Page - 1) * f.Size).Limit(f.Size).Find(&rs).Error; err != nil {
		return nil, 0, err
	}
	return rs, total, nil
}

func (s *PaymentService) Delete(ctx context.Context, id int64) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Table("ap_ledger").Where("source_doc_type = 'PAYMENT' AND source_doc_id = ?", id).Delete(nil).Error; err != nil {
			return err
		}
		return tx.Table("payment").Where("id = ?", id).Delete(nil).Error
	})
}

// generateDocNo 简单按前缀 + 日期 + 6 位 id 拼装
// 单据号精度足够（流水号可由 sys_number_rule 控制；这里用大表 id 兜底）
func generateDocNo(prefix string, bizDate time.Time) string {
	return prefix + "-" + bizDate.Format("2006-01-02") + "-" + time.Now().Format("150405.000000")
}
