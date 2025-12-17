// Package handler 定义gRPC处理器
// 处理器负责将gRPC请求转换为应用服务调用，并将结果转换为gRPC响应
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

// KnowledgeBaseHandler gRPC知识库服务处理器
type KnowledgeBaseHandler struct {
	pb.UnimplementedKnowledgeBaseServiceServer
	kbService *service.KnowledgeBaseService
}

// NewKnowledgeBaseHandler 创建知识库处理器
func NewKnowledgeBaseHandler(kbService *service.KnowledgeBaseService) *KnowledgeBaseHandler {
	return &KnowledgeBaseHandler{
		kbService: kbService,
	}
}

// CreateKnowledgeBase 创建知识库
func (h *KnowledgeBaseHandler) CreateKnowledgeBase(
	ctx context.Context,
	req *pb.CreateKnowledgeBaseRequest,
) (*pb.CreateKnowledgeBaseResponse, error) {
	// 参数验证
	if req.Name == "" {
		return nil, status.Error(codes.InvalidArgument, "name is required")
	}
	if req.OwnerId == "" {
		return nil, status.Error(codes.InvalidArgument, "owner_id is required")
	}

	// 调用应用服务
	result, err := h.kbService.Create(ctx, dto.CreateKnowledgeBaseCommand{
		Name:        req.Name,
		Description: req.Description,
		OwnerID:     req.OwnerId,
	})
	if err != nil {
		return nil, mapErrorToStatus(err)
	}

	return &pb.CreateKnowledgeBaseResponse{
		KnowledgeBase: toKnowledgeBasePb(result),
	}, nil
}

// GetKnowledgeBase 获取知识库
func (h *KnowledgeBaseHandler) GetKnowledgeBase(
	ctx context.Context,
	req *pb.GetKnowledgeBaseRequest,
) (*pb.GetKnowledgeBaseResponse, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}

	result, err := h.kbService.GetByID(ctx, req.Id)
	if err != nil {
		return nil, mapErrorToStatus(err)
	}

	return &pb.GetKnowledgeBaseResponse{
		KnowledgeBase: toKnowledgeBasePb(result),
	}, nil
}

// ListKnowledgeBases 列出知识库
func (h *KnowledgeBaseHandler) ListKnowledgeBases(
	ctx context.Context,
	req *pb.ListKnowledgeBasesRequest,
) (*pb.ListKnowledgeBasesResponse, error) {
	result, err := h.kbService.List(ctx, dto.ListKnowledgeBasesQuery{
		OwnerID:  req.OwnerId,
		Page:     int(req.Page),
		PageSize: int(req.PageSize),
	})
	if err != nil {
		return nil, mapErrorToStatus(err)
	}

	kbs := make([]*pb.KnowledgeBase, len(result.Items))
	for i, item := range result.Items {
		kbs[i] = toKnowledgeBasePb(item)
	}

	return &pb.ListKnowledgeBasesResponse{
		KnowledgeBases: kbs,
		Total:          result.Total,
		Page:           int32(result.Page),
		PageSize:       int32(result.PageSize),
	}, nil
}

// UpdateKnowledgeBase 更新知识库
func (h *KnowledgeBaseHandler) UpdateKnowledgeBase(
	ctx context.Context,
	req *pb.UpdateKnowledgeBaseRequest,
) (*pb.UpdateKnowledgeBaseResponse, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}

	result, err := h.kbService.Update(ctx, dto.UpdateKnowledgeBaseCommand{
		ID:          req.Id,
		Name:        req.Name,
		Description: req.Description,
	})
	if err != nil {
		return nil, mapErrorToStatus(err)
	}

	return &pb.UpdateKnowledgeBaseResponse{
		KnowledgeBase: toKnowledgeBasePb(result),
	}, nil
}

// DeleteKnowledgeBase 删除知识库
func (h *KnowledgeBaseHandler) DeleteKnowledgeBase(
	ctx context.Context,
	req *pb.DeleteKnowledgeBaseRequest,
) (*emptypb.Empty, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}

	if err := h.kbService.Delete(ctx, req.Id); err != nil {
		return nil, mapErrorToStatus(err)
	}

	return &emptypb.Empty{}, nil
}

// toKnowledgeBasePb 将DTO转换为protobuf消息
func toKnowledgeBasePb(dto *dto.KnowledgeBaseDTO) *pb.KnowledgeBase {
	if dto == nil {
		return nil
	}
	return &pb.KnowledgeBase{
		Id:            dto.ID,
		Name:          dto.Name,
		Description:   dto.Description,
		OwnerId:       dto.OwnerID,
		DocumentCount: int32(dto.DocumentCount),
		CreatedAt:     timestamppb.New(dto.CreatedAt),
		UpdatedAt:     timestamppb.New(dto.UpdatedAt),
	}
}

