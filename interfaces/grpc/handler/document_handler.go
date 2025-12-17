package handler

import (
	"context"

	"github.com/example/knowledge-base/application/dto"
	"github.com/example/knowledge-base/application/service"
	"github.com/example/knowledge-base/interfaces/grpc/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// DocumentHandler gRPC文档服务处理器
type DocumentHandler struct {
	pb.UnimplementedDocumentServiceServer
	docService *service.DocumentService
}

// NewDocumentHandler 创建文档处理器
func NewDocumentHandler(docService *service.DocumentService) *DocumentHandler {
	return &DocumentHandler{
		docService: docService,
	}
}

// CreateDocument 创建文档
func (h *DocumentHandler) CreateDocument(
	ctx context.Context,
	req *pb.CreateDocumentRequest,
) (*pb.CreateDocumentResponse, error) {
	// 参数验证
	if req.KnowledgeBaseId == "" {
		return nil, status.Error(codes.InvalidArgument, "knowledge_base_id is required")
	}
	if req.Title == "" {
		return nil, status.Error(codes.InvalidArgument, "title is required")
	}
	if req.AuthorId == "" {
		return nil, status.Error(codes.InvalidArgument, "author_id is required")
	}

	// 转换标签
	tags := make([]dto.TagDTO, len(req.Tags))
	for i, tag := range req.Tags {
		tags[i] = dto.TagDTO{
			Name:  tag.Name,
			Color: tag.Color,
		}
	}

	result, err := h.docService.Create(ctx, dto.CreateDocumentCommand{
		KnowledgeBaseID: req.KnowledgeBaseId,
		Title:           req.Title,
		Content:         req.Content,
		AuthorID:        req.AuthorId,
		Tags:            tags,
	})
	if err != nil {
		return nil, mapErrorToStatus(err)
	}

	return &pb.CreateDocumentResponse{
		Document: toDocumentPb(result),
	}, nil
}

// GetDocument 获取文档
func (h *DocumentHandler) GetDocument(
	ctx context.Context,
	req *pb.GetDocumentRequest,
) (*pb.GetDocumentResponse, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}

	result, err := h.docService.GetByID(ctx, req.Id)
	if err != nil {
		return nil, mapErrorToStatus(err)
	}

	return &pb.GetDocumentResponse{
		Document: toDocumentPb(result),
	}, nil
}

// ListDocuments 列出文档
func (h *DocumentHandler) ListDocuments(
	ctx context.Context,
	req *pb.ListDocumentsRequest,
) (*pb.ListDocumentsResponse, error) {
	if req.KnowledgeBaseId == "" {
		return nil, status.Error(codes.InvalidArgument, "knowledge_base_id is required")
	}

	result, err := h.docService.List(ctx, dto.ListDocumentsQuery{
		KnowledgeBaseID: req.KnowledgeBaseId,
		Status:          documentStatusToString(req.Status),
		Page:            int(req.Page),
		PageSize:        int(req.PageSize),
	})
	if err != nil {
		return nil, mapErrorToStatus(err)
	}

	docs := make([]*pb.Document, len(result.Items))
	for i, item := range result.Items {
		docs[i] = toDocumentPb(item)
	}

	return &pb.ListDocumentsResponse{
		Documents: docs,
		Total:     result.Total,
		Page:      int32(result.Page),
		PageSize:  int32(result.PageSize),
	}, nil
}

// UpdateDocument 更新文档
func (h *DocumentHandler) UpdateDocument(
	ctx context.Context,
	req *pb.UpdateDocumentRequest,
) (*pb.UpdateDocumentResponse, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}

	result, err := h.docService.Update(ctx, dto.UpdateDocumentCommand{
		ID:      req.Id,
		Title:   req.Title,
		Content: req.Content,
	})
	if err != nil {
		return nil, mapErrorToStatus(err)
	}

	return &pb.UpdateDocumentResponse{
		Document: toDocumentPb(result),
	}, nil
}

// DeleteDocument 删除文档
func (h *DocumentHandler) DeleteDocument(
	ctx context.Context,
	req *pb.DeleteDocumentRequest,
) (*emptypb.Empty, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}

	if err := h.docService.Delete(ctx, req.Id); err != nil {
		return nil, mapErrorToStatus(err)
	}

	return &emptypb.Empty{}, nil
}

// PublishDocument 发布文档
func (h *DocumentHandler) PublishDocument(
	ctx context.Context,
	req *pb.PublishDocumentRequest,
) (*pb.PublishDocumentResponse, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}

	result, err := h.docService.Publish(ctx, req.Id)
	if err != nil {
		return nil, mapErrorToStatus(err)
	}

	return &pb.PublishDocumentResponse{
		Document: toDocumentPb(result),
	}, nil
}

// ArchiveDocument 归档文档
func (h *DocumentHandler) ArchiveDocument(
	ctx context.Context,
	req *pb.ArchiveDocumentRequest,
) (*pb.ArchiveDocumentResponse, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}

	result, err := h.docService.Archive(ctx, req.Id)
	if err != nil {
		return nil, mapErrorToStatus(err)
	}

	return &pb.ArchiveDocumentResponse{
		Document: toDocumentPb(result),
	}, nil
}

// SearchDocuments 搜索文档
func (h *DocumentHandler) SearchDocuments(
	ctx context.Context,
	req *pb.SearchDocumentsRequest,
) (*pb.SearchDocumentsResponse, error) {
	result, err := h.docService.Search(ctx, dto.SearchDocumentsQuery{
		KnowledgeBaseID: req.KnowledgeBaseId,
		Keyword:         req.Keyword,
		Tags:            req.Tags,
		Status:          documentStatusToString(req.Status),
		AuthorID:        req.AuthorId,
		Page:            int(req.Page),
		PageSize:        int(req.PageSize),
	})
	if err != nil {
		return nil, mapErrorToStatus(err)
	}

	docs := make([]*pb.Document, len(result.Items))
	for i, item := range result.Items {
		docs[i] = toDocumentPb(item)
	}

	return &pb.SearchDocumentsResponse{
		Documents: docs,
		Total:     result.Total,
		Page:      int32(result.Page),
		PageSize:  int32(result.PageSize),
	}, nil
}

// AddTag 添加标签
func (h *DocumentHandler) AddTag(
	ctx context.Context,
	req *pb.AddTagRequest,
) (*pb.AddTagResponse, error) {
	if req.DocumentId == "" {
		return nil, status.Error(codes.InvalidArgument, "document_id is required")
	}
	if req.Tag == nil || req.Tag.Name == "" {
		return nil, status.Error(codes.InvalidArgument, "tag is required")
	}

	result, err := h.docService.AddTag(ctx, dto.AddTagCommand{
		DocumentID: req.DocumentId,
		TagName:    req.Tag.Name,
		TagColor:   req.Tag.Color,
	})
	if err != nil {
		return nil, mapErrorToStatus(err)
	}

	return &pb.AddTagResponse{
		Document: toDocumentPb(result),
	}, nil
}

// RemoveTag 移除标签
func (h *DocumentHandler) RemoveTag(
	ctx context.Context,
	req *pb.RemoveTagRequest,
) (*pb.RemoveTagResponse, error) {
	if req.DocumentId == "" {
		return nil, status.Error(codes.InvalidArgument, "document_id is required")
	}
	if req.TagName == "" {
		return nil, status.Error(codes.InvalidArgument, "tag_name is required")
	}

	result, err := h.docService.RemoveTag(ctx, dto.RemoveTagCommand{
		DocumentID: req.DocumentId,
		TagName:    req.TagName,
	})
	if err != nil {
		return nil, mapErrorToStatus(err)
	}

	return &pb.RemoveTagResponse{
		Document: toDocumentPb(result),
	}, nil
}

// toDocumentPb 将DTO转换为protobuf消息
func toDocumentPb(dto *dto.DocumentDTO) *pb.Document {
	if dto == nil {
		return nil
	}

	tags := make([]*pb.Tag, len(dto.Tags))
	for i, tag := range dto.Tags {
		tags[i] = &pb.Tag{
			Name:  tag.Name,
			Color: tag.Color,
		}
	}

	return &pb.Document{
		Id:              dto.ID,
		KnowledgeBaseId: dto.KnowledgeBaseID,
		Title:           dto.Title,
		Content:         dto.Content,
		Tags:            tags,
		Status:          stringToDocumentStatus(dto.Status),
		AuthorId:        dto.AuthorID,
		CreatedAt:       timestamppb.New(dto.CreatedAt),
		UpdatedAt:       timestamppb.New(dto.UpdatedAt),
	}
}

// documentStatusToString 将pb状态转换为字符串
func documentStatusToString(status pb.DocumentStatus) string {
	switch status {
	case pb.DocumentStatus_DOCUMENT_STATUS_DRAFT:
		return "draft"
	case pb.DocumentStatus_DOCUMENT_STATUS_PUBLISHED:
		return "published"
	case pb.DocumentStatus_DOCUMENT_STATUS_ARCHIVED:
		return "archived"
	default:
		return ""
	}
}

// stringToDocumentStatus 将字符串转换为pb状态
func stringToDocumentStatus(s string) pb.DocumentStatus {
	switch s {
	case "draft":
		return pb.DocumentStatus_DOCUMENT_STATUS_DRAFT
	case "published":
		return pb.DocumentStatus_DOCUMENT_STATUS_PUBLISHED
	case "archived":
		return pb.DocumentStatus_DOCUMENT_STATUS_ARCHIVED
	default:
		return pb.DocumentStatus_DOCUMENT_STATUS_UNSPECIFIED
	}
}

