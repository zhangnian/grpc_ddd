// Package service 定义应用服务
// 应用服务是用例的入口，协调领域对象完成业务操作
// 应用服务不包含业务逻辑，业务逻辑应该在领域层
package service

import (
	"context"
	"errors"

	"github.com/example/knowledge-base/application/dto"
	"github.com/example/knowledge-base/domain/entity"
	"github.com/example/knowledge-base/domain/event"
	"github.com/example/knowledge-base/domain/repository"
	"github.com/example/knowledge-base/domain/valueobject"
	"go.uber.org/zap"
)

// 应用层错误定义
var (
	ErrKnowledgeBaseNotFound = errors.New("knowledge base not found")
	ErrUnauthorized          = errors.New("unauthorized operation")
)

// KnowledgeBaseService 知识库应用服务
type KnowledgeBaseService struct {
	kbRepo         repository.KnowledgeBaseRepository
	docRepo        repository.DocumentRepository
	eventPublisher event.EventPublisher
	logger         *zap.Logger
}

// NewKnowledgeBaseService 创建知识库应用服务
func NewKnowledgeBaseService(
	kbRepo repository.KnowledgeBaseRepository,
	docRepo repository.DocumentRepository,
	eventPublisher event.EventPublisher,
	logger *zap.Logger,
) *KnowledgeBaseService {
	return &KnowledgeBaseService{
		kbRepo:         kbRepo,
		docRepo:        docRepo,
		eventPublisher: eventPublisher,
		logger:         logger,
	}
}

// publishDomainEvents 发布聚合根的领域事件
// 在事务提交后调用，确保数据一致性
func (s *KnowledgeBaseService) publishDomainEvents(events []event.DomainEvent) {
	if s.eventPublisher == nil || len(events) == 0 {
		return
	}

	for _, evt := range events {
		if err := s.eventPublisher.Publish(evt); err != nil {
			// 记录错误，但不影响主流程
			// 在实际项目中，可以考虑将失败的事件存储到 outbox 表，后续重试
			s.logger.Error("Failed to publish domain event",
				zap.String("event_name", evt.EventName()),
				zap.Time("occurred_at", evt.OccurredAt()),
				zap.Error(err),
			)
		} else {
			s.logger.Debug("Domain event published",
				zap.String("event_name", evt.EventName()),
				zap.Time("occurred_at", evt.OccurredAt()),
			)
		}
	}
}

// Create 创建知识库
func (s *KnowledgeBaseService) Create(ctx context.Context, cmd dto.CreateKnowledgeBaseCommand) (*dto.KnowledgeBaseDTO, error) {
	// 创建领域实体（业务规则在实体中验证）
	kb, err := entity.NewKnowledgeBase(
		cmd.Name,
		cmd.Description,
		valueobject.NewUserID(cmd.OwnerID),
	)
	if err != nil {
		return nil, err
	}

	// 持久化
	if err := s.kbRepo.Save(ctx, kb); err != nil {
		return nil, err
	}

	// 获取并发布领域事件（从聚合根收集）
	events := kb.DomainEvents()
	kb.ClearDomainEvents()
	s.publishDomainEvents(events)

	return dto.FromKnowledgeBaseEntity(kb), nil
}

// GetByID 根据ID获取知识库
func (s *KnowledgeBaseService) GetByID(ctx context.Context, id string) (*dto.KnowledgeBaseDTO, error) {
	kb, err := s.kbRepo.FindByID(ctx, valueobject.NewKnowledgeBaseID(id))
	if err != nil {
		return nil, err
	}
	if kb == nil {
		return nil, ErrKnowledgeBaseNotFound
	}

	return dto.FromKnowledgeBaseEntity(kb), nil
}

// List 列出知识库
func (s *KnowledgeBaseService) List(ctx context.Context, query dto.ListKnowledgeBasesQuery) (*dto.PaginatedResult[*dto.KnowledgeBaseDTO], error) {
	// 处理分页参数
	page := query.Page
	if page < 1 {
		page = 1
	}
	pageSize := query.PageSize
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}
	offset := (page - 1) * pageSize

	var kbs []*entity.KnowledgeBase
	var total int64
	var err error

	// 根据是否指定所有者查询（使用数据库层分页）
	if query.OwnerID != "" {
		kbs, total, err = s.kbRepo.FindByOwnerWithPaging(ctx, valueobject.NewUserID(query.OwnerID), offset, pageSize)
		if err != nil {
			return nil, err
		}
	} else {
		kbs, total, err = s.kbRepo.FindAll(ctx, offset, pageSize)
		if err != nil {
			return nil, err
		}
	}

	return &dto.PaginatedResult[*dto.KnowledgeBaseDTO]{
		Items:    dto.FromKnowledgeBaseEntities(kbs),
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// Update 更新知识库
func (s *KnowledgeBaseService) Update(ctx context.Context, cmd dto.UpdateKnowledgeBaseCommand) (*dto.KnowledgeBaseDTO, error) {
	kb, err := s.kbRepo.FindByID(ctx, valueobject.NewKnowledgeBaseID(cmd.ID))
	if err != nil {
		return nil, err
	}
	if kb == nil {
		return nil, ErrKnowledgeBaseNotFound
	}

	// 更新领域实体（业务规则在实体中验证）
	if cmd.Name != "" {
		if err := kb.Rename(cmd.Name); err != nil {
			return nil, err
		}
	}
	if cmd.Description != "" {
		kb.UpdateDescription(cmd.Description)
	}

	// 持久化
	if err := s.kbRepo.Save(ctx, kb); err != nil {
		return nil, err
	}

	// 获取并发布领域事件（如果有）
	events := kb.DomainEvents()
	kb.ClearDomainEvents()
	s.publishDomainEvents(events)

	return dto.FromKnowledgeBaseEntity(kb), nil
}

// Delete 删除知识库
func (s *KnowledgeBaseService) Delete(ctx context.Context, id string) error {
	kbID := valueobject.NewKnowledgeBaseID(id)

	// 检查是否存在
	exists, err := s.kbRepo.Exists(ctx, kbID)
	if err != nil {
		return err
	}
	if !exists {
		return ErrKnowledgeBaseNotFound
	}

	// 删除知识库下的所有文档
	if err := s.docRepo.DeleteByKnowledgeBase(ctx, kbID); err != nil {
		return err
	}

	// 删除知识库
	if err := s.kbRepo.Delete(ctx, kbID); err != nil {
		return err
	}

	// 发布删除事件（删除操作不涉及聚合根，直接创建事件）
	if s.eventPublisher != nil {
		evt := event.NewKnowledgeBaseDeleted(kbID)
		if err := s.eventPublisher.Publish(evt); err != nil {
			s.logger.Error("Failed to publish knowledge base deleted event",
				zap.String("knowledge_base_id", kbID.String()),
				zap.Error(err),
			)
		}
	}

	return nil
}
