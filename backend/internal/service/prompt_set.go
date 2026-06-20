package service

import (
	"context"

	"github.com/YunBright/ClearTrade/backend/internal/errs"
	"github.com/YunBright/ClearTrade/backend/internal/model"
	"github.com/YunBright/ClearTrade/backend/internal/repository"
)

// PromptSetService 商品图提示词集合业务
type PromptSetService struct{ repo *repository.PromptSetRepo }

func NewPromptSetService(repo *repository.PromptSetRepo) *PromptSetService {
	return &PromptSetService{repo: repo}
}

// List 名称模糊 + 分页
func (s *PromptSetService) List(ctx context.Context, f repository.ListFilter) ([]*model.PromptSet, int64, error) {
	// BaseRepo.List 的第二、三个参数为 codeCol/nameCol，本表只有 name，所以传 "" + "name"
	// 由于没有 enabled 默认 true 的需求，这里手工拼一份让 BaseRepo 的 Enabled 过滤不影响
	return s.repo.List(ctx, f, "", "name")
}

// GetByID 按 id 取
func (s *PromptSetService) GetByID(ctx context.Context, id int64) (*model.PromptSet, error) {
	m, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, errs.Wrap(errs.ErrInternal.Code, "查询失败", 500, err)
	}
	if m == nil {
		return nil, errs.ErrNotFound
	}
	return m, nil
}

// Create 新建
func (s *PromptSetService) Create(ctx context.Context, m *model.PromptSet) error {
	if m == nil || m.Name == "" {
		return errs.ErrInvalidInput
	}
	if m.Items == nil {
		m.Items = []model.PromptItem{}
	}
	return mapGormErr(s.repo.Create(ctx, m))
}

// Update 更新 name 与 items
func (s *PromptSetService) Update(ctx context.Context, id int64, m *model.PromptSet) error {
	if m == nil || m.Name == "" {
		return errs.ErrInvalidInput
	}
	if m.Items == nil {
		m.Items = []model.PromptItem{}
	}
	return s.repo.Update(ctx, id, map[string]interface{}{
		"name":  m.Name,
		"items": m.Items,
	})
}

// SoftDelete 软删
func (s *PromptSetService) SoftDelete(ctx context.Context, id int64) error {
	return s.repo.SoftDelete(ctx, id)
}
