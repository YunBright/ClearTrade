package repository

import (
	"context"

	"github.com/YunBright/ClearTrade/backend/internal/model"
	"gorm.io/gorm"
)

// SysAccountRepo
type SysAccountRepo struct{ *BaseRepo[model.SysAccount] }

func NewSysAccountRepo(db *gorm.DB) *SysAccountRepo {
	return &SysAccountRepo{NewBaseRepo[model.SysAccount](db, "sys_account")}
}

// SysOptionRepo
type SysOptionRepo struct{ *BaseRepo[model.SysOption] }

func NewSysOptionRepo(db *gorm.DB) *SysOptionRepo {
	return &SysOptionRepo{NewBaseRepo[model.SysOption](db, "sys_option")}
}

// GetOption 按 key 取值
func (r *SysOptionRepo) GetOption(ctx context.Context, key string) (string, bool) {
	var o model.SysOption
	if err := r.DB.WithContext(ctx).Table(r.TableName).Where("option_key = ?", key).First(&o).Error; err != nil {
		return "", false
	}
	return o.OptionValue, true
}

// AllOptions 取所有选项为 map
func (r *SysOptionRepo) AllOptions(ctx context.Context) (map[string]string, error) {
	var os []model.SysOption
	if err := r.DB.WithContext(ctx).Table(r.TableName).Find(&os).Error; err != nil {
		return nil, err
	}
	out := make(map[string]string, len(os))
	for _, o := range os {
		out[o.OptionKey] = o.OptionValue
	}
	return out, nil
}

// SysNumberRuleRepo
type SysNumberRuleRepo struct{ *BaseRepo[model.SysNumberRule] }

func NewSysNumberRuleRepo(db *gorm.DB) *SysNumberRuleRepo {
	return &SysNumberRuleRepo{NewBaseRepo[model.SysNumberRule](db, "sys_number_rule")}
}

// GetByDocType 按 doc_type 查
func (r *SysNumberRuleRepo) GetByDocType(ctx context.Context, docType string) (*model.SysNumberRule, error) {
	var n model.SysNumberRule
	if err := r.DB.WithContext(ctx).Table(r.TableName).Where("doc_type = ?", docType).First(&n).Error; err != nil {
		return nil, err
	}
	return &n, nil
}

// SysPeriodRepo
type SysPeriodRepo struct{ *BaseRepo[model.SysPeriod] }

func NewSysPeriodRepo(db *gorm.DB) *SysPeriodRepo {
	return &SysPeriodRepo{NewBaseRepo[model.SysPeriod](db, "sys_period")}
}

// Current 取当前期间
func (r *SysPeriodRepo) Current(ctx context.Context) (*model.SysPeriod, error) {
	var p model.SysPeriod
	if err := r.DB.WithContext(ctx).Table(r.TableName).Where("is_current = ?", true).First(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}
