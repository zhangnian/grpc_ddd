// Package entity 定义领域实体
// 实体是具有唯一标识的领域对象，其身份在整个生命周期内保持不变
package entity

import (
	"errors"
	"time"

	"github.com/example/knowledge-base/domain/event"
	"github.com/example/knowledge-base/domain/valueobject"
	"github.com/google/uuid"
)

// KnowledgeBase 知识库聚合根
// 聚合根是DDD中的核心概念，它是聚合的入口点，负责维护聚合内的一致性
type KnowledgeBase struct {
	id           valueobject.KnowledgeBaseID // 知识库唯一标识
	name         string                      // 知识库名称
	description  string                      // 知识库描述
	owner        valueobject.UserID          // 所有者ID
	documents    []*Document                 // 包含的文档列表
	createdAt    time.Time                   // 创建时间
	updatedAt    time.Time                   // 更新时间
	version      int                         // 版本号，用于乐观锁
	domainEvents []event.DomainEvent         // 领域事件列表
}

// 领域错误定义
var (
	ErrKnowledgeBaseNameEmpty     = errors.New("knowledge base name cannot be empty")
	ErrKnowledgeBaseNameTooLong   = errors.New("knowledge base name too long (max 100 characters)")
	ErrKnowledgeBaseOwnerRequired = errors.New("knowledge base owner is required")
	ErrDocumentNotFound           = errors.New("document not found in knowledge base")
	ErrDocumentAlreadyExists      = errors.New("document already exists in knowledge base")
)

// NewKnowledgeBase 创建新的知识库
// 这是一个工厂方法，封装了创建知识库的业务规则
func NewKnowledgeBase(name, description string, owner valueobject.UserID) (*KnowledgeBase, error) {
	if name == "" {
		return nil, ErrKnowledgeBaseNameEmpty
	}
	if len(name) > 100 {
		return nil, ErrKnowledgeBaseNameTooLong
	}
	if owner.IsEmpty() {
		return nil, ErrKnowledgeBaseOwnerRequired
	}

	now := time.Now()
	kb := &KnowledgeBase{
		id:          valueobject.NewKnowledgeBaseID(uuid.New().String()),
		name:        name,
		description: description,
		owner:       owner,
		documents:   make([]*Document, 0),
		createdAt:   now,
		updatedAt:   now,
		version:     1,
		domainEvents: make([]event.DomainEvent, 0),
	}

	// 记录创建事件
	kb.recordDomainEvent(event.NewKnowledgeBaseCreated(kb.id, kb.name, kb.owner))

	return kb, nil
}

// ReconstructKnowledgeBase 重建知识库实体（从持久化层恢复）
// 这个方法用于从数据库重建实体，不执行业务验证
func ReconstructKnowledgeBase(
	id valueobject.KnowledgeBaseID,
	name, description string,
	owner valueobject.UserID,
	documents []*Document,
	createdAt, updatedAt time.Time,
	version int,
) *KnowledgeBase {
	return &KnowledgeBase{
		id:           id,
		name:         name,
		description:  description,
		owner:        owner,
		documents:    documents,
		createdAt:    createdAt,
		updatedAt:    updatedAt,
		version:      version,
		domainEvents: make([]event.DomainEvent, 0), // 重建时不包含事件
	}
}

// ID 获取知识库ID
func (kb *KnowledgeBase) ID() valueobject.KnowledgeBaseID {
	return kb.id
}

// Name 获取知识库名称
func (kb *KnowledgeBase) Name() string {
	return kb.name
}

// Description 获取知识库描述
func (kb *KnowledgeBase) Description() string {
	return kb.description
}

// Owner 获取所有者ID
func (kb *KnowledgeBase) Owner() valueobject.UserID {
	return kb.owner
}

// Documents 获取文档列表（返回副本以保护内部状态）
func (kb *KnowledgeBase) Documents() []*Document {
	docs := make([]*Document, len(kb.documents))
	copy(docs, kb.documents)
	return docs
}

// CreatedAt 获取创建时间
func (kb *KnowledgeBase) CreatedAt() time.Time {
	return kb.createdAt
}

// UpdatedAt 获取更新时间
func (kb *KnowledgeBase) UpdatedAt() time.Time {
	return kb.updatedAt
}

// Version 获取版本号
func (kb *KnowledgeBase) Version() int {
	return kb.version
}

// Rename 重命名知识库
// 这是一个领域行为，封装了修改名称的业务规则
func (kb *KnowledgeBase) Rename(newName string) error {
	if newName == "" {
		return ErrKnowledgeBaseNameEmpty
	}
	if len(newName) > 100 {
		return ErrKnowledgeBaseNameTooLong
	}

	kb.name = newName
	kb.markUpdated()
	return nil
}

// UpdateDescription 更新描述
func (kb *KnowledgeBase) UpdateDescription(description string) {
	kb.description = description
	kb.markUpdated()
}

// AddDocument 添加文档到知识库
// 这是聚合根的职责，确保文档添加的一致性
func (kb *KnowledgeBase) AddDocument(doc *Document) error {
	for _, d := range kb.documents {
		if d.ID().Equals(doc.ID()) {
			return ErrDocumentAlreadyExists
		}
	}

	kb.documents = append(kb.documents, doc)
	kb.markUpdated()
	return nil
}

// RemoveDocument 从知识库移除文档
func (kb *KnowledgeBase) RemoveDocument(docID valueobject.DocumentID) error {
	for i, d := range kb.documents {
		if d.ID().Equals(docID) {
			kb.documents = append(kb.documents[:i], kb.documents[i+1:]...)
			kb.markUpdated()
			// 记录删除事件（如果需要）
			return nil
		}
	}
	return ErrDocumentNotFound
}

// FindDocument 查找文档
func (kb *KnowledgeBase) FindDocument(docID valueobject.DocumentID) (*Document, error) {
	for _, d := range kb.documents {
		if d.ID().Equals(docID) {
			return d, nil
		}
	}
	return nil, ErrDocumentNotFound
}

// DocumentCount 获取文档数量
func (kb *KnowledgeBase) DocumentCount() int {
	return len(kb.documents)
}

// DomainEvents 获取领域事件列表（返回副本）
func (kb *KnowledgeBase) DomainEvents() []event.DomainEvent {
	events := make([]event.DomainEvent, len(kb.domainEvents))
	copy(events, kb.domainEvents)
	return events
}

// ClearDomainEvents 清空领域事件列表
// 在事件发布后调用，避免重复发布
func (kb *KnowledgeBase) ClearDomainEvents() {
	kb.domainEvents = nil
}

// recordDomainEvent 记录领域事件
func (kb *KnowledgeBase) recordDomainEvent(evt event.DomainEvent) {
	kb.domainEvents = append(kb.domainEvents, evt)
}

// markUpdated 标记更新时间和版本
func (kb *KnowledgeBase) markUpdated() {
	kb.updatedAt = time.Now()
	kb.version++
}

