package repository

import (
	"github.com/YunBright/ClearTrade/backend/internal/model"
	"gorm.io/gorm"
)

// PromptSetRepo 商品图提示词集合 repo
// 直接复用 BaseRepo[List/GetByID/Create/Update/SoftDelete]
// 列表查询走 BaseRepo.List（按 name 模糊 + 分页）
type PromptSetRepo struct{ *BaseRepo[model.PromptSet] }

func NewPromptSetRepo(db *gorm.DB) *PromptSetRepo {
	return &PromptSetRepo{NewBaseRepo[model.PromptSet](db, "tools_prompt_set")}
}
