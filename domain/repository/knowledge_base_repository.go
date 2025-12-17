// Package repository 定义仓储接口
// 仓储接口定义在领域层，但实现在基础设施层
// 这是依赖倒置原则的体现：高层模块不依赖低层模块，两者都依赖抽象
package repository

import (
	"context"

	"github.com/example/knowledge-base/domain/entity"
	"github.com/example/knowledge-base/domain/valueobject"
)

// KnowledgeBaseRepository 知识库仓储接口
// 仓储是领域对象的集合的抽象，提供了访问领域对象的方式
type KnowledgeBaseRepository interface {
	// Save 保存知识库（创建或更新）
	Save(ctx context.Context, kb *entity.KnowledgeBase) error

	// FindByID 根据ID查找知识库
	FindByID(ctx context.Context, id valueobject.KnowledgeBaseID) (*entity.KnowledgeBase, error)

	// FindByOwner 查找用户的所有知识库（已废弃，使用 FindByOwnerWithPaging）
	// Deprecated: 使用 FindByOwnerWithPaging 代替，避免内存中分页
	FindByOwner(ctx context.Context, ownerID valueobject.UserID) ([]*entity.KnowledgeBase, error)

	// FindByOwnerWithPaging 查找用户的知识库（分页）
	FindByOwnerWithPaging(ctx context.Context, ownerID valueobject.UserID, offset, limit int) ([]*entity.KnowledgeBase, int64, error)

	// FindAll 查找所有知识库（分页）
	FindAll(ctx context.Context, offset, limit int) ([]*entity.KnowledgeBase, int64, error)

	// Delete 删除知识库
	Delete(ctx context.Context, id valueobject.KnowledgeBaseID) error

	// Exists 检查知识库是否存在
	Exists(ctx context.Context, id valueobject.KnowledgeBaseID) (bool, error)
}

