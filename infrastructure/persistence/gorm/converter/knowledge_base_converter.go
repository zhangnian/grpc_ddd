// Package converter 提供领域实体与数据模型之间的转换
// 这是DDD + GORM的关键实践：保持领域层纯净，转换逻辑封装在基础设施层
package converter

import (
	"github.com/example/knowledge-base/domain/entity"
	"github.com/example/knowledge-base/domain/valueobject"
	"github.com/example/knowledge-base/infrastructure/persistence/gorm/model"
)

// KnowledgeBaseToDO 将领域实体转换为数据模型
func KnowledgeBaseToDO(kb *entity.KnowledgeBase) *model.KnowledgeBaseDO {
	if kb == nil {
		return nil
	}

	return &model.KnowledgeBaseDO{
		ID:          kb.ID().String(),
		Name:        kb.Name(),
		Description: kb.Description(),
		OwnerID:     kb.Owner().String(),
		Version:     kb.Version(),
		CreatedAt:   kb.CreatedAt(),
		UpdatedAt:   kb.UpdatedAt(),
	}
}

// KnowledgeBaseFromDO 将数据模型转换为领域实体
// 注意：不包含Documents，需要单独加载（遵循聚合边界）
func KnowledgeBaseFromDO(do *model.KnowledgeBaseDO) *entity.KnowledgeBase {
	if do == nil {
		return nil
	}

	// 使用重建方法，不触发业务验证
	return entity.ReconstructKnowledgeBase(
		valueobject.NewKnowledgeBaseID(do.ID),
		do.Name,
		do.Description,
		valueobject.NewUserID(do.OwnerID),
		nil, // Documents需要单独加载
		do.CreatedAt,
		do.UpdatedAt,
		do.Version,
	)
}

// KnowledgeBasesFromDO 批量转换
func KnowledgeBasesFromDO(dos []*model.KnowledgeBaseDO) []*entity.KnowledgeBase {
	entities := make([]*entity.KnowledgeBase, len(dos))
	for i, do := range dos {
		entities[i] = KnowledgeBaseFromDO(do)
	}
	return entities
}

