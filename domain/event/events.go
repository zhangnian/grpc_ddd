// Package event 定义领域事件
// 领域事件是领域中发生的重要事情，可以触发其他操作
package event

import (
	"time"

	"github.com/example/knowledge-base/domain/valueobject"
)

// DomainEvent 领域事件接口
type DomainEvent interface {
	EventName() string
	OccurredAt() time.Time
}

// BaseEvent 事件基类
type BaseEvent struct {
	occurredAt time.Time
}

// OccurredAt 返回事件发生时间
func (e BaseEvent) OccurredAt() time.Time {
	return e.occurredAt
}

// KnowledgeBaseCreated 知识库创建事件
type KnowledgeBaseCreated struct {
	BaseEvent
	KnowledgeBaseID valueobject.KnowledgeBaseID
	Name            string
	OwnerID         valueobject.UserID
}

// EventName 返回事件名称
func (e KnowledgeBaseCreated) EventName() string {
	return "knowledge_base.created"
}

// NewKnowledgeBaseCreated 创建知识库创建事件
func NewKnowledgeBaseCreated(kbID valueobject.KnowledgeBaseID, name string, ownerID valueobject.UserID) KnowledgeBaseCreated {
	return KnowledgeBaseCreated{
		BaseEvent:       BaseEvent{occurredAt: time.Now()},
		KnowledgeBaseID: kbID,
		Name:            name,
		OwnerID:         ownerID,
	}
}

// KnowledgeBaseDeleted 知识库删除事件
type KnowledgeBaseDeleted struct {
	BaseEvent
	KnowledgeBaseID valueobject.KnowledgeBaseID
}

// EventName 返回事件名称
func (e KnowledgeBaseDeleted) EventName() string {
	return "knowledge_base.deleted"
}

// NewKnowledgeBaseDeleted 创建知识库删除事件
func NewKnowledgeBaseDeleted(kbID valueobject.KnowledgeBaseID) KnowledgeBaseDeleted {
	return KnowledgeBaseDeleted{
		BaseEvent:       BaseEvent{occurredAt: time.Now()},
		KnowledgeBaseID: kbID,
	}
}

// DocumentCreated 文档创建事件
type DocumentCreated struct {
	BaseEvent
	DocumentID      valueobject.DocumentID
	KnowledgeBaseID valueobject.KnowledgeBaseID
	Title           string
	AuthorID        valueobject.UserID
}

// EventName 返回事件名称
func (e DocumentCreated) EventName() string {
	return "document.created"
}

// NewDocumentCreated 创建文档创建事件
func NewDocumentCreated(
	docID valueobject.DocumentID,
	kbID valueobject.KnowledgeBaseID,
	title string,
	authorID valueobject.UserID,
) DocumentCreated {
	return DocumentCreated{
		BaseEvent:       BaseEvent{occurredAt: time.Now()},
		DocumentID:      docID,
		KnowledgeBaseID: kbID,
		Title:           title,
		AuthorID:        authorID,
	}
}

// DocumentPublished 文档发布事件
type DocumentPublished struct {
	BaseEvent
	DocumentID      valueobject.DocumentID
	KnowledgeBaseID valueobject.KnowledgeBaseID
}

// EventName 返回事件名称
func (e DocumentPublished) EventName() string {
	return "document.published"
}

// NewDocumentPublished 创建文档发布事件
func NewDocumentPublished(docID valueobject.DocumentID, kbID valueobject.KnowledgeBaseID) DocumentPublished {
	return DocumentPublished{
		BaseEvent:       BaseEvent{occurredAt: time.Now()},
		DocumentID:      docID,
		KnowledgeBaseID: kbID,
	}
}

// EventPublisher 事件发布者接口
type EventPublisher interface {
	Publish(event DomainEvent) error
}

