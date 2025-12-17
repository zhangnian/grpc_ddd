package dto

import (
	"time"

	"github.com/example/knowledge-base/domain/entity"
)

// TagDTO 标签DTO
type TagDTO struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

// DocumentDTO 文档数据传输对象
type DocumentDTO struct {
	ID              string    `json:"id"`
	KnowledgeBaseID string    `json:"knowledge_base_id"`
	Title           string    `json:"title"`
	Content         string    `json:"content"`
	Tags            []TagDTO  `json:"tags"`
	Status          string    `json:"status"`
	AuthorID        string    `json:"author_id"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// FromDocumentEntity 从实体转换为DTO
func FromDocumentEntity(doc *entity.Document) *DocumentDTO {
	tags := make([]TagDTO, len(doc.Tags()))
	for i, tag := range doc.Tags() {
		tags[i] = TagDTO{
			Name:  tag.Name(),
			Color: tag.Color(),
		}
	}

	return &DocumentDTO{
		ID:              doc.ID().String(),
		KnowledgeBaseID: doc.KnowledgeBaseID().String(),
		Title:           doc.Title(),
		Content:         doc.Content(),
		Tags:            tags,
		Status:          string(doc.Status()),
		AuthorID:        doc.Author().String(),
		CreatedAt:       doc.CreatedAt(),
		UpdatedAt:       doc.UpdatedAt(),
	}
}

// FromDocumentEntities 批量转换
func FromDocumentEntities(docs []*entity.Document) []*DocumentDTO {
	dtos := make([]*DocumentDTO, len(docs))
	for i, doc := range docs {
		dtos[i] = FromDocumentEntity(doc)
	}
	return dtos
}

// CreateDocumentCommand 创建文档命令
type CreateDocumentCommand struct {
	KnowledgeBaseID string   `json:"knowledge_base_id"`
	Title           string   `json:"title"`
	Content         string   `json:"content"`
	AuthorID        string   `json:"author_id"`
	Tags            []TagDTO `json:"tags"`
}

// UpdateDocumentCommand 更新文档命令
type UpdateDocumentCommand struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

// AddTagCommand 添加标签命令
type AddTagCommand struct {
	DocumentID string `json:"document_id"`
	TagName    string `json:"tag_name"`
	TagColor   string `json:"tag_color"`
}

// RemoveTagCommand 移除标签命令
type RemoveTagCommand struct {
	DocumentID string `json:"document_id"`
	TagName    string `json:"tag_name"`
}

// SearchDocumentsQuery 搜索文档查询
type SearchDocumentsQuery struct {
	KnowledgeBaseID string   `json:"knowledge_base_id"`
	Keyword         string   `json:"keyword"`
	Tags            []string `json:"tags"`
	Status          string   `json:"status"`
	AuthorID        string   `json:"author_id"`
	Page            int      `json:"page"`
	PageSize        int      `json:"page_size"`
}

// ListDocumentsQuery 列出文档查询
type ListDocumentsQuery struct {
	KnowledgeBaseID string `json:"knowledge_base_id"`
	Status          string `json:"status"`
	Page            int    `json:"page"`
	PageSize        int    `json:"page_size"`
}

