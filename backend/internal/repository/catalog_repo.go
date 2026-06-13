package repository

import (
	"context"
	"errors"

	"github.com/YunBright/ClearTrade/backend/internal/model"
	"gorm.io/gorm"
)

// ProductCategoryRepo
type ProductCategoryRepo struct{ *BaseRepo[model.ProductCategory] }

func NewProductCategoryRepo(db *gorm.DB) *ProductCategoryRepo {
	return &ProductCategoryRepo{NewBaseRepo[model.ProductCategory](db, "product_category")}
}

// UnitRepo
type UnitRepo struct{ *BaseRepo[model.Unit] }

func NewUnitRepo(db *gorm.DB) *UnitRepo {
	return &UnitRepo{NewBaseRepo[model.Unit](db, "unit")}
}

// WarehouseRepo
type WarehouseRepo struct{ *BaseRepo[model.Warehouse] }

func NewWarehouseRepo(db *gorm.DB) *WarehouseRepo {
	return &WarehouseRepo{NewBaseRepo[model.Warehouse](db, "warehouse")}
}

// ProductRepo
type ProductRepo struct{ *BaseRepo[model.Product] }

func NewProductRepo(db *gorm.DB) *ProductRepo {
	return &ProductRepo{NewBaseRepo[model.Product](db, "product")}
}

// GetByCode 通过编码查
func (r *ProductRepo) GetByCode(ctx context.Context, code string) (*model.Product, error) {
	var p model.Product
	err := r.DB.WithContext(ctx).Table(r.TableName).Where("code = ?", code).First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &p, err
}

// ProductUnitRepo
type ProductUnitRepo struct{ *BaseRepo[model.ProductUnit] }

func NewProductUnitRepo(db *gorm.DB) *ProductUnitRepo {
	return &ProductUnitRepo{NewBaseRepo[model.ProductUnit](db, "product_unit")}
}

// ListByProduct 查某商品的多单位
func (r *ProductUnitRepo) ListByProduct(ctx context.Context, productID int64) ([]model.ProductUnit, error) {
	var us []model.ProductUnit
	err := r.DB.WithContext(ctx).Table(r.TableName).
		Where("product_id = ?", productID).
		Order("is_base DESC, id ASC").
		Find(&us).Error
	return us, err
}

// GetByProductAndUnit 查商品在某个单位下的配置（用于开单时取 conversion / 单价）
// 未配置返回 (nil, nil)
func (r *ProductUnitRepo) GetByProductAndUnit(ctx context.Context, productID, unitID int64) (*model.ProductUnit, error) {
	var pu model.ProductUnit
	err := r.DB.WithContext(ctx).Table(r.TableName).
		Where("product_id = ? AND unit_id = ?", productID, unitID).
		First(&pu).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &pu, nil
}

// AddUnit 增加
func (r *ProductUnitRepo) AddUnit(ctx context.Context, pu *model.ProductUnit) error {
	return r.DB.WithContext(ctx).Table(r.TableName).Create(pu).Error
}

// RemoveUnit 删除
func (r *ProductUnitRepo) RemoveUnit(ctx context.Context, productID, unitID int64) error {
	return r.DB.WithContext(ctx).Table(r.TableName).
		Where("product_id = ? AND unit_id = ?", productID, unitID).
		Delete(&model.ProductUnit{}).Error
}

// ReplaceAll 事务里批量替换某商品的全部多单位行
// 调用方应已经在 service 层做完 validateUnits 校验
func (r *ProductUnitRepo) ReplaceAll(ctx context.Context, productID int64, list []model.ProductUnit) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Table(r.TableName).
			Where("product_id = ?", productID).
			Delete(&model.ProductUnit{}).Error; err != nil {
			return err
		}
		for i := range list {
			list[i].ID = 0 // 强制重新分配
			list[i].ProductID = productID
			if err := tx.Table(r.TableName).Create(&list[i]).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
