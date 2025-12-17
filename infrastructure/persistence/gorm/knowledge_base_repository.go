// Package gorm 提供基于GORM的仓储实现
package gorm

import (
	"context"
	"errors"

	"github.com/example/knowledge-base/domain/entity"
	"github.com/example/knowledge-base/domain/repository"
	"github.com/example/knowledge-base/domain/valueobject"
	"github.com/example/knowledge-base/infrastructure/persistence/gorm/converter"
	"github.com/example/knowledge-base/infrastructure/persistence/gorm/model"
	"gorm.io/gorm"
)

// KnowledgeBaseRepository GORM知识库仓储实现
type KnowledgeBaseRepository struct {
	db *gorm.DB
}

// NewKnowledgeBaseRepository 创建GORM仓储实例
func NewKnowledgeBaseRepository(db *gorm.DB) *KnowledgeBaseRepository {
	return &KnowledgeBaseRepository{db: db}
}

// 确保实现了接口
var _ repository.KnowledgeBaseRepository = (*KnowledgeBaseRepository)(nil)

// Save 保存知识库
func (r *KnowledgeBaseRepository) Save(ctx context.Context, kb *entity.KnowledgeBase) error {
	// 转换为数据模型
	do := converter.KnowledgeBaseToDO(kb)

	// 使用事务保证一致性
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 检查是否已存在
		var existing model.KnowledgeBaseDO
		err := tx.Where("id = ?", do.ID).First(&existing).Error

		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				// 不存在，创建
				return tx.Create(do).Error
			}
			return err
		}

		// 已存在，更新（使用乐观锁）
		result := tx.Model(&model.KnowledgeBaseDO{}).
			Where("id = ? AND version = ?", do.ID, existing.Version).
			Updates(map[string]interface{}{
				"name":        do.Name,
				"description": do.Description,
				"version":     do.Version,
				"updated_at":  do.UpdatedAt,
			})

		if result.Error != nil {
			return result.Error
		}

		// 乐观锁检查：如果没有更新任何行，说明版本冲突
		if result.RowsAffected == 0 {
			return errors.New("optimistic lock: knowledge base was modified by another transaction")
		}

		return nil
	})
}

// FindByID 根据ID查找知识库
func (r *KnowledgeBaseRepository) FindByID(ctx context.Context, id valueobject.KnowledgeBaseID) (*entity.KnowledgeBase, error) {
	var do model.KnowledgeBaseDO
	err := r.db.WithContext(ctx).Where("id = ?", id.String()).First(&do).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return converter.KnowledgeBaseFromDO(&do), nil
}

// FindByOwner 查找用户的所有知识库
func (r *KnowledgeBaseRepository) FindByOwner(ctx context.Context, ownerID valueobject.UserID) ([]*entity.KnowledgeBase, error) {
	var dos []*model.KnowledgeBaseDO
	err := r.db.WithContext(ctx).
		Where("owner_id = ?", ownerID.String()).
		Order("created_at DESC").
		Find(&dos).Error

	if err != nil {
		return nil, err
	}

	return converter.KnowledgeBasesFromDO(dos), nil
}

// FindByOwnerWithPaging 查找用户的知识库（分页）
func (r *KnowledgeBaseRepository) FindByOwnerWithPaging(ctx context.Context, ownerID valueobject.UserID, offset, limit int) ([]*entity.KnowledgeBase, int64, error) {
	var dos []*model.KnowledgeBaseDO
	var total int64

	// 查询总数
	if err := r.db.WithContext(ctx).
		Model(&model.KnowledgeBaseDO{}).
		Where("owner_id = ?", ownerID.String()).
		Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	err := r.db.WithContext(ctx).
		Where("owner_id = ?", ownerID.String()).
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&dos).Error

	if err != nil {
		return nil, 0, err
	}

	return converter.KnowledgeBasesFromDO(dos), total, nil
}

// FindAll 查找所有知识库（分页）
func (r *KnowledgeBaseRepository) FindAll(ctx context.Context, offset, limit int) ([]*entity.KnowledgeBase, int64, error) {
	var dos []*model.KnowledgeBaseDO
	var total int64

	// 查询总数
	if err := r.db.WithContext(ctx).Model(&model.KnowledgeBaseDO{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	err := r.db.WithContext(ctx).
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&dos).Error

	if err != nil {
		return nil, 0, err
	}

	return converter.KnowledgeBasesFromDO(dos), total, nil
}

// Delete 删除知识库（软删除）
func (r *KnowledgeBaseRepository) Delete(ctx context.Context, id valueobject.KnowledgeBaseID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 软删除知识库
		if err := tx.Where("id = ?", id.String()).Delete(&model.KnowledgeBaseDO{}).Error; err != nil {
			return err
		}

		// 软删除关联的文档
		if err := tx.Where("knowledge_base_id = ?", id.String()).Delete(&model.DocumentDO{}).Error; err != nil {
			return err
		}

		return nil
	})
}

// Exists 检查知识库是否存在
func (r *KnowledgeBaseRepository) Exists(ctx context.Context, id valueobject.KnowledgeBaseID) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&model.KnowledgeBaseDO{}).
		Where("id = ?", id.String()).
		Count(&count).Error

	if err != nil {
		return false, err
	}

	return count > 0, nil
}

