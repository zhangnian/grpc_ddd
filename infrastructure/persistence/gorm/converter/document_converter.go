package converter

import (
	"github.com/example/knowledge-base/domain/entity"
	"github.com/example/knowledge-base/domain/valueobject"
	"github.com/example/knowledge-base/infrastructure/persistence/gorm/model"
)

// DocumentToDO 将领域实体转换为数据模型
func DocumentToDO(doc *entity.Document) (*model.DocumentDO, []*model.DocumentTagDO) {
	if doc == nil {
		return nil, nil
	}

	// 转换主体
	docDO := &model.DocumentDO{
		ID:              doc.ID().String(),
		KnowledgeBaseID: doc.KnowledgeBaseID().String(),
		Title:           doc.Title(),
		Content:         doc.Content(),
		Status:          string(doc.Status()),
		AuthorID:        doc.Author().String(),
		CreatedAt:       doc.CreatedAt(),
		UpdatedAt:       doc.UpdatedAt(),
	}

	// 转换标签
	tags := doc.Tags()
	tagDOs := make([]*model.DocumentTagDO, len(tags))
	for i, tag := range tags {
		tagDOs[i] = &model.DocumentTagDO{
			DocumentID: doc.ID().String(),
			TagName:    tag.Name(),
			TagColor:   tag.Color(),
		}
	}

	return docDO, tagDOs
}

// DocumentFromDO 将数据模型转换为领域实体
func DocumentFromDO(do *model.DocumentDO, tagDOs []*model.DocumentTagDO) *entity.Document {
	if do == nil {
		return nil
	}

	// 转换标签
	tags := make([]valueobject.Tag, 0, len(tagDOs))
	for _, tagDO := range tagDOs {
		tag, err := valueobject.NewTag(tagDO.TagName, tagDO.TagColor)
		if err != nil {
			continue // 忽略无效标签
		}
		tags = append(tags, tag)
	}

	// 重建实体
	return entity.ReconstructDocument(
		valueobject.NewDocumentID(do.ID),
		valueobject.NewKnowledgeBaseID(do.KnowledgeBaseID),
		do.Title,
		do.Content,
		tags,
		entity.DocumentStatus(do.Status),
		valueobject.NewUserID(do.AuthorID),
		do.CreatedAt,
		do.UpdatedAt,
	)
}

// DocumentsFromDO 批量转换
// 注意：需要预先加载标签
func DocumentsFromDO(dos []*model.DocumentDO) []*entity.Document {
	entities := make([]*entity.Document, len(dos))
	for i, do := range dos {
		// 标签已经通过Preload加载到do.Tags
		entities[i] = DocumentFromDO(do, do.Tags)
	}
	return entities
}

