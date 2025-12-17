// Package dto 定义数据传输对象
// DTO用于在层之间传输数据，与领域实体分离
package dto

import (
	"time"

	"github.com/example/knowledge-base/domain/entity"
)

// KnowledgeBaseDTO 知识库数据传输对象
type KnowledgeBaseDTO struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	OwnerID       string    `json:"owner_id"`
	DocumentCount int       `json:"document_count"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// FromKnowledgeBaseEntity 从实体转换为DTO
func FromKnowledgeBaseEntity(kb *entity.KnowledgeBase) *KnowledgeBaseDTO {
	return &KnowledgeBaseDTO{
		ID:            kb.ID().String(),
		Name:          kb.Name(),
		Description:   kb.Description(),
		OwnerID:       kb.Owner().String(),
		DocumentCount: kb.DocumentCount(),
		CreatedAt:     kb.CreatedAt(),
		UpdatedAt:     kb.UpdatedAt(),
	}
}

// FromKnowledgeBaseEntities 批量转换
func FromKnowledgeBaseEntities(kbs []*entity.KnowledgeBase) []*KnowledgeBaseDTO {
	dtos := make([]*KnowledgeBaseDTO, len(kbs))
	for i, kb := range kbs {
		dtos[i] = FromKnowledgeBaseEntity(kb)
	}
	return dtos
}

// CreateKnowledgeBaseCommand 创建知识库命令
type CreateKnowledgeBaseCommand struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	OwnerID     string `json:"owner_id"`
}

// UpdateKnowledgeBaseCommand 更新知识库命令
type UpdateKnowledgeBaseCommand struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// ListKnowledgeBasesQuery 列出知识库查询
type ListKnowledgeBasesQuery struct {
	OwnerID  string `json:"owner_id"`
	Page     int    `json:"page"`
	PageSize int    `json:"page_size"`
}

// PaginatedResult 分页结果
type PaginatedResult[T any] struct {
	Items    []T   `json:"items"`
	Total    int64 `json:"total"`
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
}

