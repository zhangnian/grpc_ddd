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

// 文档相关错误
var (
	ErrDocumentNotFound = errors.New("document not found")
)

// DocumentService 文档应用服务
type DocumentService struct {
	docRepo        repository.DocumentRepository
	kbRepo         repository.KnowledgeBaseRepository
	eventPublisher event.EventPublisher
	logger         *zap.Logger
}

// NewDocumentService 创建文档应用服务
func NewDocumentService(
	docRepo repository.DocumentRepository,
	kbRepo repository.KnowledgeBaseRepository,
	eventPublisher event.EventPublisher,
	logger *zap.Logger,
) *DocumentService {
	return &DocumentService{
		docRepo:        docRepo,
		kbRepo:         kbRepo,
		eventPublisher: eventPublisher,
		logger:         logger,
	}
}

// publishDomainEvents 发布聚合根的领域事件
func (s *DocumentService) publishDomainEvents(events []event.DomainEvent) {
	if s.eventPublisher == nil || len(events) == 0 {
		return
	}

	for _, evt := range events {
		if err := s.eventPublisher.Publish(evt); err != nil {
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

// Create 创建文档
func (s *DocumentService) Create(ctx context.Context, cmd dto.CreateDocumentCommand) (*dto.DocumentDTO, error) {
	// 验证知识库存在
	kbID := valueobject.NewKnowledgeBaseID(cmd.KnowledgeBaseID)
	exists, err := s.kbRepo.Exists(ctx, kbID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrKnowledgeBaseNotFound
	}

	// 创建文档实体
	doc, err := entity.NewDocument(
		kbID,
		cmd.Title,
		cmd.Content,
		valueobject.NewUserID(cmd.AuthorID),
	)
	if err != nil {
		return nil, err
	}

	// 添加初始标签
	for _, tagDTO := range cmd.Tags {
		tag, err := valueobject.NewTag(tagDTO.Name, tagDTO.Color)
		if err != nil {
			continue // 忽略无效标签
		}
		doc.AddTag(tag)
	}

	// 持久化
	if err := s.docRepo.Save(ctx, doc); err != nil {
		return nil, err
	}

	// 获取并发布领域事件（从聚合根收集）
	events := doc.DomainEvents()
	doc.ClearDomainEvents()
	s.publishDomainEvents(events)

	return dto.FromDocumentEntity(doc), nil
}

// GetByID 根据ID获取文档
func (s *DocumentService) GetByID(ctx context.Context, id string) (*dto.DocumentDTO, error) {
	doc, err := s.docRepo.FindByID(ctx, valueobject.NewDocumentID(id))
	if err != nil {
		return nil, err
	}
	if doc == nil {
		return nil, ErrDocumentNotFound
	}

	return dto.FromDocumentEntity(doc), nil
}

// List 列出知识库下的文档
func (s *DocumentService) List(ctx context.Context, query dto.ListDocumentsQuery) (*dto.PaginatedResult[*dto.DocumentDTO], error) {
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

	kbID := valueobject.NewKnowledgeBaseID(query.KnowledgeBaseID)
	docs, total, err := s.docRepo.FindByKnowledgeBaseWithPaging(ctx, kbID, offset, pageSize)
	if err != nil {
		return nil, err
	}

	return &dto.PaginatedResult[*dto.DocumentDTO]{
		Items:    dto.FromDocumentEntities(docs),
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// Update 更新文档
func (s *DocumentService) Update(ctx context.Context, cmd dto.UpdateDocumentCommand) (*dto.DocumentDTO, error) {
	doc, err := s.docRepo.FindByID(ctx, valueobject.NewDocumentID(cmd.ID))
	if err != nil {
		return nil, err
	}
	if doc == nil {
		return nil, ErrDocumentNotFound
	}

	// 更新标题
	if cmd.Title != "" {
		if err := doc.UpdateTitle(cmd.Title); err != nil {
			return nil, err
		}
	}

	// 更新内容
	if cmd.Content != "" {
		doc.UpdateContent(cmd.Content)
	}

	// 持久化
	if err := s.docRepo.Save(ctx, doc); err != nil {
		return nil, err
	}

	// 获取并发布领域事件（如果有）
	events := doc.DomainEvents()
	doc.ClearDomainEvents()
	s.publishDomainEvents(events)

	return dto.FromDocumentEntity(doc), nil
}

// Delete 删除文档
func (s *DocumentService) Delete(ctx context.Context, id string) error {
	docID := valueobject.NewDocumentID(id)

	doc, err := s.docRepo.FindByID(ctx, docID)
	if err != nil {
		return err
	}
	if doc == nil {
		return ErrDocumentNotFound
	}

	return s.docRepo.Delete(ctx, docID)
}

// Publish 发布文档
func (s *DocumentService) Publish(ctx context.Context, id string) (*dto.DocumentDTO, error) {
	doc, err := s.docRepo.FindByID(ctx, valueobject.NewDocumentID(id))
	if err != nil {
		return nil, err
	}
	if doc == nil {
		return nil, ErrDocumentNotFound
	}

	// 调用领域行为
	if err := doc.Publish(); err != nil {
		return nil, err
	}

	// 持久化
	if err := s.docRepo.Save(ctx, doc); err != nil {
		return nil, err
	}

	// 获取并发布领域事件（从聚合根收集）
	events := doc.DomainEvents()
	doc.ClearDomainEvents()
	s.publishDomainEvents(events)

	return dto.FromDocumentEntity(doc), nil
}

// Archive 归档文档
func (s *DocumentService) Archive(ctx context.Context, id string) (*dto.DocumentDTO, error) {
	doc, err := s.docRepo.FindByID(ctx, valueobject.NewDocumentID(id))
	if err != nil {
		return nil, err
	}
	if doc == nil {
		return nil, ErrDocumentNotFound
	}

	doc.Archive()

	if err := s.docRepo.Save(ctx, doc); err != nil {
		return nil, err
	}

	return dto.FromDocumentEntity(doc), nil
}

// Search 搜索文档
func (s *DocumentService) Search(ctx context.Context, query dto.SearchDocumentsQuery) (*dto.PaginatedResult[*dto.DocumentDTO], error) {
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

	// 构建搜索查询
	searchQuery := repository.DocumentSearchQuery{
		Keyword:  query.Keyword,
		Tags:     query.Tags,
		AuthorID: valueobject.NewUserID(query.AuthorID),
		Offset:   offset,
		Limit:    pageSize,
	}

	if query.KnowledgeBaseID != "" {
		searchQuery.KnowledgeBaseID = valueobject.NewKnowledgeBaseID(query.KnowledgeBaseID)
	}
	if query.Status != "" {
		searchQuery.Status = entity.DocumentStatus(query.Status)
	}

	docs, total, err := s.docRepo.Search(ctx, searchQuery)
	if err != nil {
		return nil, err
	}

	return &dto.PaginatedResult[*dto.DocumentDTO]{
		Items:    dto.FromDocumentEntities(docs),
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// AddTag 添加标签
func (s *DocumentService) AddTag(ctx context.Context, cmd dto.AddTagCommand) (*dto.DocumentDTO, error) {
	doc, err := s.docRepo.FindByID(ctx, valueobject.NewDocumentID(cmd.DocumentID))
	if err != nil {
		return nil, err
	}
	if doc == nil {
		return nil, ErrDocumentNotFound
	}

	tag, err := valueobject.NewTag(cmd.TagName, cmd.TagColor)
	if err != nil {
		return nil, err
	}

	doc.AddTag(tag)

	if err := s.docRepo.Save(ctx, doc); err != nil {
		return nil, err
	}

	// 获取并发布领域事件（如果有）
	events := doc.DomainEvents()
	doc.ClearDomainEvents()
	s.publishDomainEvents(events)

	return dto.FromDocumentEntity(doc), nil
}

// RemoveTag 移除标签
func (s *DocumentService) RemoveTag(ctx context.Context, cmd dto.RemoveTagCommand) (*dto.DocumentDTO, error) {
	doc, err := s.docRepo.FindByID(ctx, valueobject.NewDocumentID(cmd.DocumentID))
	if err != nil {
		return nil, err
	}
	if doc == nil {
		return nil, ErrDocumentNotFound
	}

	doc.RemoveTag(cmd.TagName)

	if err := s.docRepo.Save(ctx, doc); err != nil {
		return nil, err
	}

	// 获取并发布领域事件（如果有）
	events := doc.DomainEvents()
	doc.ClearDomainEvents()
	s.publishDomainEvents(events)

	return dto.FromDocumentEntity(doc), nil
}

