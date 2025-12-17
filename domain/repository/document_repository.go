package repository

import (
	"context"

	"github.com/example/knowledge-base/domain/entity"
	"github.com/example/knowledge-base/domain/valueobject"
)

// DocumentRepository 文档仓储接口
type DocumentRepository interface {
	// Save 保存文档
	Save(ctx context.Context, doc *entity.Document) error

	// FindByID 根据ID查找文档
	FindByID(ctx context.Context, id valueobject.DocumentID) (*entity.Document, error)

	// FindByKnowledgeBase 查找知识库下的所有文档
	FindByKnowledgeBase(ctx context.Context, kbID valueobject.KnowledgeBaseID) ([]*entity.Document, error)

	// FindByKnowledgeBaseWithPaging 分页查找知识库下的文档
	FindByKnowledgeBaseWithPaging(
		ctx context.Context,
		kbID valueobject.KnowledgeBaseID,
		offset, limit int,
	) ([]*entity.Document, int64, error)

	// Search 搜索文档
	Search(ctx context.Context, query DocumentSearchQuery) ([]*entity.Document, int64, error)

	// Delete 删除文档
	Delete(ctx context.Context, id valueobject.DocumentID) error

	// DeleteByKnowledgeBase 删除知识库下的所有文档
	DeleteByKnowledgeBase(ctx context.Context, kbID valueobject.KnowledgeBaseID) error
}

// DocumentSearchQuery 文档搜索查询条件
type DocumentSearchQuery struct {
	KnowledgeBaseID valueobject.KnowledgeBaseID // 限定知识库（可选）
	Keyword         string                      // 关键词（标题或内容）
	Tags            []string                    // 标签过滤
	Status          entity.DocumentStatus       // 状态过滤
	AuthorID        valueobject.UserID          // 作者过滤
	Offset          int                         // 分页偏移
	Limit           int                         // 分页大小
}

