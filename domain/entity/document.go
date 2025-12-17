package entity

import (
	"errors"
	"time"

	"github.com/example/knowledge-base/domain/event"
	"github.com/example/knowledge-base/domain/valueobject"
	"github.com/google/uuid"
)

// DocumentStatus 文档状态
type DocumentStatus string

const (
	DocumentStatusDraft     DocumentStatus = "draft"     // 草稿
	DocumentStatusPublished DocumentStatus = "published" // 已发布
	DocumentStatusArchived  DocumentStatus = "archived"  // 已归档
)

// Document 文档实体
type Document struct {
	id              valueobject.DocumentID      // 文档唯一标识
	knowledgeBaseID valueobject.KnowledgeBaseID // 所属知识库ID
	title           string                      // 文档标题
	content         string                      // 文档内容
	tags            []valueobject.Tag           // 标签列表
	status          DocumentStatus              // 文档状态
	author          valueobject.UserID          // 作者ID
	createdAt       time.Time                   // 创建时间
	updatedAt       time.Time                   // 更新时间
	domainEvents    []event.DomainEvent         // 领域事件列表
}

// 领域错误定义
var (
	ErrDocumentTitleEmpty    = errors.New("document title cannot be empty")
	ErrDocumentTitleTooLong  = errors.New("document title too long (max 200 characters)")
	ErrDocumentAuthorInvalid = errors.New("document author is required")
	ErrInvalidDocumentStatus = errors.New("invalid document status")
	ErrCannotPublishDraft    = errors.New("cannot publish empty document")
)

// NewDocument 创建新文档
func NewDocument(
	knowledgeBaseID valueobject.KnowledgeBaseID,
	title, content string,
	author valueobject.UserID,
) (*Document, error) {
	if title == "" {
		return nil, ErrDocumentTitleEmpty
	}
	if len(title) > 200 {
		return nil, ErrDocumentTitleTooLong
	}
	if author.IsEmpty() {
		return nil, ErrDocumentAuthorInvalid
	}

	now := time.Now()
	doc := &Document{
		id:              valueobject.NewDocumentID(uuid.New().String()),
		knowledgeBaseID: knowledgeBaseID,
		title:           title,
		content:         content,
		tags:            make([]valueobject.Tag, 0),
		status:          DocumentStatusDraft,
		author:          author,
		createdAt:       now,
		updatedAt:       now,
		domainEvents:    make([]event.DomainEvent, 0),
	}

	// 记录创建事件
	doc.recordDomainEvent(event.NewDocumentCreated(doc.id, doc.knowledgeBaseID, doc.title, doc.author))

	return doc, nil
}

// ReconstructDocument 重建文档实体（从持久化层恢复）
func ReconstructDocument(
	id valueobject.DocumentID,
	knowledgeBaseID valueobject.KnowledgeBaseID,
	title, content string,
	tags []valueobject.Tag,
	status DocumentStatus,
	author valueobject.UserID,
	createdAt, updatedAt time.Time,
) *Document {
	return &Document{
		id:              id,
		knowledgeBaseID: knowledgeBaseID,
		title:           title,
		content:         content,
		tags:            tags,
		status:          status,
		author:          author,
		createdAt:       createdAt,
		updatedAt:       updatedAt,
		domainEvents:    make([]event.DomainEvent, 0), // 重建时不包含事件
	}
}

// Getters

// ID 获取文档ID
func (d *Document) ID() valueobject.DocumentID {
	return d.id
}

// KnowledgeBaseID 获取所属知识库ID
func (d *Document) KnowledgeBaseID() valueobject.KnowledgeBaseID {
	return d.knowledgeBaseID
}

// Title 获取文档标题
func (d *Document) Title() string {
	return d.title
}

// Content 获取文档内容
func (d *Document) Content() string {
	return d.content
}

// Tags 获取标签列表（返回副本）
func (d *Document) Tags() []valueobject.Tag {
	tags := make([]valueobject.Tag, len(d.tags))
	copy(tags, d.tags)
	return tags
}

// Status 获取文档状态
func (d *Document) Status() DocumentStatus {
	return d.status
}

// Author 获取作者ID
func (d *Document) Author() valueobject.UserID {
	return d.author
}

// CreatedAt 获取创建时间
func (d *Document) CreatedAt() time.Time {
	return d.createdAt
}

// UpdatedAt 获取更新时间
func (d *Document) UpdatedAt() time.Time {
	return d.updatedAt
}

// 领域行为

// UpdateTitle 更新文档标题
func (d *Document) UpdateTitle(title string) error {
	if title == "" {
		return ErrDocumentTitleEmpty
	}
	if len(title) > 200 {
		return ErrDocumentTitleTooLong
	}

	d.title = title
	d.markUpdated()
	return nil
}

// UpdateContent 更新文档内容
func (d *Document) UpdateContent(content string) {
	d.content = content
	d.markUpdated()
}

// AddTag 添加标签
func (d *Document) AddTag(tag valueobject.Tag) {
	// 检查是否已存在相同标签
	for _, t := range d.tags {
		if t.Equals(tag) {
			return
		}
	}
	d.tags = append(d.tags, tag)
	d.markUpdated()
}

// RemoveTag 移除标签
func (d *Document) RemoveTag(tagName string) {
	for i, t := range d.tags {
		if t.Name() == tagName {
			d.tags = append(d.tags[:i], d.tags[i+1:]...)
			d.markUpdated()
			return
		}
	}
}

// DomainEvents 获取领域事件列表（返回副本）
func (d *Document) DomainEvents() []event.DomainEvent {
	events := make([]event.DomainEvent, len(d.domainEvents))
	copy(events, d.domainEvents)
	return events
}

// ClearDomainEvents 清空领域事件列表
func (d *Document) ClearDomainEvents() {
	d.domainEvents = nil
}

// recordDomainEvent 记录领域事件
func (d *Document) recordDomainEvent(evt event.DomainEvent) {
	d.domainEvents = append(d.domainEvents, evt)
}

// Publish 发布文档
func (d *Document) Publish() error {
	if d.content == "" {
		return ErrCannotPublishDraft
	}
	d.status = DocumentStatusPublished
	d.markUpdated()
	// 记录发布事件
	d.recordDomainEvent(event.NewDocumentPublished(d.id, d.knowledgeBaseID))
	return nil
}

// Archive 归档文档
func (d *Document) Archive() {
	d.status = DocumentStatusArchived
	d.markUpdated()
}

// ToDraft 转为草稿
func (d *Document) ToDraft() {
	d.status = DocumentStatusDraft
	d.markUpdated()
}

// IsPublished 是否已发布
func (d *Document) IsPublished() bool {
	return d.status == DocumentStatusPublished
}

// markUpdated 标记更新时间
func (d *Document) markUpdated() {
	d.updatedAt = time.Now()
}

