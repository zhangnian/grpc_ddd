package handler

import (
	"errors"

	"github.com/example/knowledge-base/application/service"
	"github.com/example/knowledge-base/domain/entity"
	"github.com/example/knowledge-base/domain/valueobject"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// mapErrorToStatus 将领域错误映射为gRPC状态
// 这是一个重要的最佳实践：在接口层统一处理错误映射
func mapErrorToStatus(err error) error {
	if err == nil {
		return nil
	}

	// 知识库相关错误
	switch {
	case errors.Is(err, service.ErrKnowledgeBaseNotFound):
		return status.Error(codes.NotFound, "knowledge base not found")
	case errors.Is(err, entity.ErrKnowledgeBaseNameEmpty):
		return status.Error(codes.InvalidArgument, "knowledge base name cannot be empty")
	case errors.Is(err, entity.ErrKnowledgeBaseNameTooLong):
		return status.Error(codes.InvalidArgument, "knowledge base name too long")
	case errors.Is(err, entity.ErrKnowledgeBaseOwnerRequired):
		return status.Error(codes.InvalidArgument, "knowledge base owner is required")

	// 文档相关错误
	case errors.Is(err, service.ErrDocumentNotFound):
		return status.Error(codes.NotFound, "document not found")
	case errors.Is(err, entity.ErrDocumentTitleEmpty):
		return status.Error(codes.InvalidArgument, "document title cannot be empty")
	case errors.Is(err, entity.ErrDocumentTitleTooLong):
		return status.Error(codes.InvalidArgument, "document title too long")
	case errors.Is(err, entity.ErrDocumentAuthorInvalid):
		return status.Error(codes.InvalidArgument, "document author is required")
	case errors.Is(err, entity.ErrCannotPublishDraft):
		return status.Error(codes.FailedPrecondition, "cannot publish empty document")

	// 标签相关错误
	case errors.Is(err, valueobject.ErrTagNameEmpty):
		return status.Error(codes.InvalidArgument, "tag name cannot be empty")
	case errors.Is(err, valueobject.ErrTagNameTooLong):
		return status.Error(codes.InvalidArgument, "tag name too long")

	// 授权错误
	case errors.Is(err, service.ErrUnauthorized):
		return status.Error(codes.PermissionDenied, "unauthorized operation")

	default:
		// 未知错误映射为内部错误
		return status.Error(codes.Internal, "internal server error")
	}
}

