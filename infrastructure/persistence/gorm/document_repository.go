package gorm

import (
	"context"
	"errors"
	"strings"

	"github.com/example/knowledge-base/domain/entity"
	"github.com/example/knowledge-base/domain/repository"
	"github.com/example/knowledge-base/domain/valueobject"
	"github.com/example/knowledge-base/infrastructure/persistence/gorm/converter"
	"github.com/example/knowledge-base/infrastructure/persistence/gorm/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// DocumentRepository GORM文档仓储实现
type DocumentRepository struct {
	db *gorm.DB
}

// NewDocumentRepository 创建GORM文档仓储
func NewDocumentRepository(db *gorm.DB) *DocumentRepository {
	return &DocumentRepository{db: db}
}

// 确保实现了接口
var _ repository.DocumentRepository = (*DocumentRepository)(nil)

// Save 保存文档
func (r *DocumentRepository) Save(ctx context.Context, doc *entity.Document) error {
	// 转换为数据模型
	docDO, tagDOs := converter.DocumentToDO(doc)

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 检查是否已存在
		var existing model.DocumentDO
		err := tx.Where("id = ?", docDO.ID).First(&existing).Error

		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				// 不存在，创建文档
				if err := tx.Create(docDO).Error; err != nil {
					return err
				}
			} else {
				return err
			}
		} else {
			// 已存在，更新文档
			if err := tx.Model(&model.DocumentDO{}).
				Where("id = ?", docDO.ID).
				Updates(map[string]interface{}{
					"title":      docDO.Title,
					"content":    docDO.Content,
					"status":     docDO.Status,
					"updated_at": docDO.UpdatedAt,
				}).Error; err != nil {
				return err
			}
		}

		// 更新标签：先删除旧标签，再插入新标签
		if err := tx.Where("document_id = ?", docDO.ID).Delete(&model.DocumentTagDO{}).Error; err != nil {
			return err
		}

		if len(tagDOs) > 0 {
			if err := tx.Create(&tagDOs).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

// FindByID 根据ID查找文档
func (r *DocumentRepository) FindByID(ctx context.Context, id valueobject.DocumentID) (*entity.Document, error) {
	var do model.DocumentDO
	err := r.db.WithContext(ctx).
		Preload("Tags"). // 预加载标签
		Where("id = ?", id.String()).
		First(&do).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return converter.DocumentFromDO(&do, do.Tags), nil
}

// FindByKnowledgeBase 查找知识库下的所有文档
func (r *DocumentRepository) FindByKnowledgeBase(ctx context.Context, kbID valueobject.KnowledgeBaseID) ([]*entity.Document, error) {
	var dos []*model.DocumentDO
	err := r.db.WithContext(ctx).
		Preload("Tags").
		Where("knowledge_base_id = ?", kbID.String()).
		Order("created_at DESC").
		Find(&dos).Error

	if err != nil {
		return nil, err
	}

	return converter.DocumentsFromDO(dos), nil
}

// FindByKnowledgeBaseWithPaging 分页查找知识库下的文档
func (r *DocumentRepository) FindByKnowledgeBaseWithPaging(
	ctx context.Context,
	kbID valueobject.KnowledgeBaseID,
	offset, limit int,
) ([]*entity.Document, int64, error) {
	var dos []*model.DocumentDO
	var total int64

	// 查询总数
	query := r.db.WithContext(ctx).Model(&model.DocumentDO{}).
		Where("knowledge_base_id = ?", kbID.String())

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	err := query.
		Preload("Tags").
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&dos).Error

	if err != nil {
		return nil, 0, err
	}

	return converter.DocumentsFromDO(dos), total, nil
}

// Search 搜索文档
func (r *DocumentRepository) Search(ctx context.Context, q repository.DocumentSearchQuery) ([]*entity.Document, int64, error) {
	var dos []*model.DocumentDO
	var total int64

	// 构建查询
	query := r.db.WithContext(ctx).Model(&model.DocumentDO{})

	// 知识库过滤
	if !q.KnowledgeBaseID.IsEmpty() {
		query = query.Where("knowledge_base_id = ?", q.KnowledgeBaseID.String())
	}

	// 关键词搜索（标题或内容）
	if q.Keyword != "" {
		keyword := "%" + strings.ToLower(q.Keyword) + "%"
		query = query.Where("LOWER(title) LIKE ? OR LOWER(content) LIKE ?", keyword, keyword)
	}

	// 状态过滤
	if q.Status != "" {
		query = query.Where("status = ?", string(q.Status))
	}

	// 作者过滤
	if !q.AuthorID.IsEmpty() {
		query = query.Where("author_id = ?", q.AuthorID.String())
	}

	// 标签过滤
	if len(q.Tags) > 0 {
		// 子查询：查找包含所有指定标签的文档
		subQuery := r.db.Model(&model.DocumentTagDO{}).
			Select("document_id").
			Where("tag_name IN ?", q.Tags).
			Group("document_id").
			Having("COUNT(DISTINCT tag_name) = ?", len(q.Tags))

		query = query.Where("id IN (?)", subQuery)
	}

	// 查询总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	err := query.
		Preload("Tags").
		Order("created_at DESC").
		Offset(q.Offset).
		Limit(q.Limit).
		Find(&dos).Error

	if err != nil {
		return nil, 0, err
	}

	return converter.DocumentsFromDO(dos), total, nil
}

// Delete 删除文档（软删除）
func (r *DocumentRepository) Delete(ctx context.Context, id valueobject.DocumentID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 软删除文档
		if err := tx.Where("id = ?", id.String()).Delete(&model.DocumentDO{}).Error; err != nil {
			return err
		}

		// 删除关联的标签
		if err := tx.Where("document_id = ?", id.String()).Delete(&model.DocumentTagDO{}).Error; err != nil {
			return err
		}

		return nil
	})
}

// DeleteByKnowledgeBase 删除知识库下的所有文档
func (r *DocumentRepository) DeleteByKnowledgeBase(ctx context.Context, kbID valueobject.KnowledgeBaseID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 查找所有文档ID
		var docIDs []string
		if err := tx.Model(&model.DocumentDO{}).
			Where("knowledge_base_id = ?", kbID.String()).
			Pluck("id", &docIDs).Error; err != nil {
			return err
		}

		if len(docIDs) == 0 {
			return nil
		}

		// 删除所有标签
		if err := tx.Where("document_id IN ?", docIDs).Delete(&model.DocumentTagDO{}).Error; err != nil {
			return err
		}

		// 软删除所有文档
		if err := tx.Where("knowledge_base_id = ?", kbID.String()).Delete(&model.DocumentDO{}).Error; err != nil {
			return err
		}

		return nil
	})
}

// BatchCreate 批量创建文档（GORM特有优化）
// 这是一个扩展方法，展示GORM的批量插入能力
func (r *DocumentRepository) BatchCreate(ctx context.Context, docs []*entity.Document) error {
	if len(docs) == 0 {
		return nil
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		docDOs := make([]*model.DocumentDO, len(docs))
		allTagDOs := make([]*model.DocumentTagDO, 0)

		for i, doc := range docs {
			docDO, tagDOs := converter.DocumentToDO(doc)
			docDOs[i] = docDO
			allTagDOs = append(allTagDOs, tagDOs...)
		}

		// 批量插入文档
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).CreateInBatches(docDOs, 100).Error; err != nil {
			return err
		}

		// 批量插入标签
		if len(allTagDOs) > 0 {
			if err := tx.CreateInBatches(allTagDOs, 100).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

