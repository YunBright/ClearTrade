package repository

import (
	"context"
	"time"

	"github.com/YunBright/ClearTrade/backend/internal/model"
	"gorm.io/gorm"
)

// DocHeaderRepo
type DocHeaderRepo struct{ *BaseRepo[model.DocHeader] }

func NewDocHeaderRepo(db *gorm.DB) *DocHeaderRepo {
	return &DocHeaderRepo{NewBaseRepo[model.DocHeader](db, "doc_header")}
}

// DocFilter 单据查询
type DocFilter struct {
	DocType  string
	Status   string
	PartyID  *int64
	From     *time.Time
	To       *time.Time
	Keyword  string // 模糊 doc_no / party_name
	Page     int
	Size     int
}

// List 列表
func (r *DocHeaderRepo) List(ctx context.Context, f DocFilter) ([]model.DocHeader, int64, error) {
	q := r.DB.WithContext(ctx).Table(r.TableName)
	if f.DocType != "" {
		q = q.Where("doc_type = ?", f.DocType)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	if f.PartyID != nil {
		q = q.Where("party_id = ?", *f.PartyID)
	}
	if f.From != nil {
		q = q.Where("biz_date >= ?", *f.From)
	}
	if f.To != nil {
		q = q.Where("biz_date <= ?", *f.To)
	}
	if f.Keyword != "" {
		kw := "%" + f.Keyword + "%"
		q = q.Where("doc_no ILIKE ? OR party_name ILIKE ?", kw, kw)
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
	var ds []model.DocHeader
	if err := q.Order("biz_date DESC, id DESC").
		Offset((f.Page - 1) * f.Size).Limit(f.Size).
		Find(&ds).Error; err != nil {
		return nil, 0, err
	}
	return ds, total, nil
}

// ListByParty 某往来单位的所有单据
func (r *DocHeaderRepo) ListByParty(ctx context.Context, partyType string, partyID int64, limit int) ([]model.DocHeader, error) {
	if limit < 1 {
		limit = 50
	}
	var ds []model.DocHeader
	err := r.DB.WithContext(ctx).Table(r.TableName).
		Where("party_type = ? AND party_id = ?", partyType, partyID).
		Order("biz_date DESC, id DESC").Limit(limit).
		Find(&ds).Error
	return ds, err
}

// GetWithLines 查单据+明细
func (r *DocHeaderRepo) GetWithLines(ctx context.Context, id int64) (*model.DocHeader, []model.DocLine, error) {
	var h model.DocHeader
	if err := r.DB.WithContext(ctx).Table(r.TableName).Where("id = ?", id).First(&h).Error; err != nil {
		return nil, nil, err
	}
	var lines []model.DocLine
	if err := r.DB.WithContext(ctx).Table("doc_line").Where("doc_id = ?", id).Order("line_no ASC").Find(&lines).Error; err != nil {
		return nil, nil, err
	}
	return &h, lines, nil
}

// DocLineRepo
type DocLineRepo struct{ *BaseRepo[model.DocLine] }

func NewDocLineRepo(db *gorm.DB) *DocLineRepo {
	return &DocLineRepo{NewBaseRepo[model.DocLine](db, "doc_line")}
}

// ListByDoc 查某单据的全部行
func (r *DocLineRepo) ListByDoc(ctx context.Context, docID int64) ([]model.DocLine, error) {
	var ls []model.DocLine
	err := r.DB.WithContext(ctx).Table(r.TableName).
		Where("doc_id = ?", docID).
		Order("line_no ASC").Find(&ls).Error
	return ls, err
}

// SumReturnedQty 累计已退货数量
func (r *DocLineRepo) SumReturnedQty(ctx context.Context, sourceLineID int64) (float64, error) {
	type R struct {
		Sum float64 `gorm:"column:sum"`
	}
	var rs []R
	q := r.DB.WithContext(ctx).Table(r.TableName+" l").
		Select("COALESCE(SUM(l.quantity), 0) AS sum").
		Joins("JOIN doc_header h ON h.id = l.doc_id").
		Where("l.source_line_id = ? AND h.doc_type = 'ST' AND h.status = 'POSTED'", sourceLineID)
	if err := q.Scan(&rs).Error; err != nil {
		return 0, err
	}
	if len(rs) == 0 {
		return 0, nil
	}
	return rs[0].Sum, nil
}
