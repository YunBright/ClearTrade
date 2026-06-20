package model

import "time"

// PromptItem 单个图片槽位（与前端 PromptItem 1:1，存于 items JSONB 内部）
type PromptItem struct {
	Index       int    `json:"index"`       // 1-based 序号
	Title       string `json:"title"`       // 标题
	Scene       string `json:"scene"`       // 场景（居家生活/日常使用/...）
	ProductName string `json:"productName"` // 商品名称
	KeyFeatures string `json:"keyFeatures"` // 商品卖点
	Style       string `json:"style"`       // 风格
	FinalPrompt string `json:"finalPrompt"` // 最终提示词
}

// PromptSet 提示词集合
type PromptSet struct {
	ID        int64        `gorm:"primaryKey;column:id" json:"id"`
	Name      string       `gorm:"column:name;size:100;not null" json:"name"`
	Items     []PromptItem `gorm:"column:items;type:jsonb;not null;serializer:json" json:"items"`
	Enabled   bool         `gorm:"column:enabled;not null;default:true" json:"enabled"`
	CreatedBy *int64       `gorm:"column:created_by" json:"created_by,omitempty"`
	CreatedAt time.Time    `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt time.Time    `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`
}

func (PromptSet) TableName() string { return "tools_prompt_set" }
