package repository

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"
)

// BaseRepo 通用 CRUD 基类
// M 是带 gorm.Model 或带 ID 字段的实体
// 所有 entity repo 嵌入此结构以获得 List/GetByID/Create/Update/SoftDelete/Options
type BaseRepo[M any] struct {
	DB        *gorm.DB
	TableName string
}

// NewBaseRepo 构造基类
func NewBaseRepo[M any](db *gorm.DB, tableName string) *BaseRepo[M] {
	return &BaseRepo[M]{DB: db, TableName: tableName}
}

// DBWithCtx 带 ctx 的 db
func (b *BaseRepo[M]) DBWithCtx(ctx context.Context) *gorm.DB {
	return b.DB.WithContext(ctx).Table(b.TableName)
}

// GetByID 按 id 查
func (b *BaseRepo[M]) GetByID(ctx context.Context, id int64) (*M, error) {
	var m M
	err := b.DBWithCtx(ctx).Where("id = ?", id).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// Create 插入
func (b *BaseRepo[M]) Create(ctx context.Context, m *M) error {
	return b.DBWithCtx(ctx).Create(m).Error
}

// Update 按 id 更新（pointer 字段零值也会写）
func (b *BaseRepo[M]) Update(ctx context.Context, id int64, updates map[string]interface{}) error {
	return b.DBWithCtx(ctx).Where("id = ?", id).Updates(updates).Error
}

// SoftDelete 软删：enabled = false
func (b *BaseRepo[M]) SoftDelete(ctx context.Context, id int64) error {
	return b.DBWithCtx(ctx).Where("id = ?", id).Update("enabled", false).Error
}

// ListFilter 通用过滤
type ListFilter struct {
	Keyword  string // 模糊匹配 code/name
	ParentID *int64 // 树形
	Enabled  *bool
	Page     int
	Size     int
	OrderBy  string // e.g. "id desc"
}

// List 列表
func (b *BaseRepo[M]) List(ctx context.Context, f ListFilter, codeCol, nameCol string) ([]*M, int64, error) {
	q := b.DBWithCtx(ctx)
	if f.Keyword != "" {
		kw := "%" + f.Keyword + "%"
		if codeCol != "" && nameCol != "" {
			q = q.Where(codeCol+" ILIKE ? OR "+nameCol+" ILIKE ?", kw, kw)
		} else if codeCol != "" {
			q = q.Where(codeCol+" ILIKE ?", kw)
		} else if nameCol != "" {
			q = q.Where(nameCol+" ILIKE ?", kw)
		}
	}
	if f.ParentID != nil {
		q = q.Where("parent_id = ?", *f.ParentID)
	}
	if f.Enabled != nil {
		q = q.Where("enabled = ?", *f.Enabled)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if f.OrderBy != "" {
		q = q.Order(f.OrderBy)
	} else {
		q = q.Order("id ASC")
	}
	if f.Page < 1 {
		f.Page = 1
	}
	if f.Size < 1 || f.Size > 500 {
		f.Size = 20
	}
	q = q.Offset((f.Page - 1) * f.Size).Limit(f.Size)

	var ms []M
	if err := q.Find(&ms).Error; err != nil {
		return nil, 0, err
	}
	out := make([]*M, 0, len(ms))
	for i := range ms {
		out = append(out, &ms[i])
	}
	return out, total, nil
}

// Option 轻量下拉项
type Option struct {
	ID   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

// Options 下拉选项（默认按 code 升序）
func (b *BaseRepo[M]) Options(ctx context.Context, extra string) ([]Option, error) {
	q := b.DBWithCtx(ctx).Select("id, code, name").Where("enabled = ?", true)
	if extra != "" {
		// 调用方传入的额外 WHERE 条件（AND ...）
		q = q.Where(strings.TrimPrefix(extra, "AND "))
	}
	var opts []Option
	if err := q.Order("code ASC").Find(&opts).Error; err != nil {
		return nil, err
	}
	return opts, nil
}

// TreeNode 树形结构
type TreeNode struct {
	ID       int64       `json:"id"`
	Code     string      `json:"code"`
	Name     string      `json:"name"`
	ParentID *int64      `json:"parent_id,omitempty"`
	Children []*TreeNode `json:"children,omitempty"`
}

// Tree 返回整棵树
func (b *BaseRepo[M]) Tree(ctx context.Context) ([]*TreeNode, error) {
	q := b.DBWithCtx(ctx).Select("id, code, name, parent_id").Order("id ASC")
	var rows []struct {
		ID       int64  `gorm:"column:id"`
		Code     string `gorm:"column:code"`
		Name     string `gorm:"column:name"`
		ParentID *int64 `gorm:"column:parent_id"`
	}
	if err := q.Scan(&rows).Error; err != nil {
		return nil, err
	}

	// 建 id → node 映射
	idx := make(map[int64]*TreeNode, len(rows))
	for i := range rows {
		idx[rows[i].ID] = &TreeNode{
			ID: rows[i].ID, Code: rows[i].Code, Name: rows[i].Name, ParentID: rows[i].ParentID,
		}
	}
	roots := make([]*TreeNode, 0)
	for i := range rows {
		n := idx[rows[i].ID]
		if rows[i].ParentID == nil {
			roots = append(roots, n)
			continue
		}
		p, ok := idx[*rows[i].ParentID]
		if !ok {
			roots = append(roots, n)
			continue
		}
		p.Children = append(p.Children, n)
	}
	return roots, nil
}
