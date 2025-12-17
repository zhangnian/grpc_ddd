// Package interceptor 提供gRPC拦截器
// 拦截器是gRPC的中间件，用于处理横切关注点如日志、认证、监控等
package interceptor

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// requestIDKey 请求ID的context key
type requestIDKey struct{}

// GetRequestID 从context获取请求ID
func GetRequestID(ctx context.Context) string {
	if id, ok := ctx.Value(requestIDKey{}).(string); ok {
		return id
	}
	return ""
}

// LoggingInterceptor 日志拦截器
type LoggingInterceptor struct {
	logger *zap.Logger
}

// NewLoggingInterceptor 创建日志拦截器
func NewLoggingInterceptor(logger *zap.Logger) *LoggingInterceptor {
	return &LoggingInterceptor{
		logger: logger,
	}
}

// UnaryServerInterceptor 一元RPC服务端拦截器
// 用于记录请求日志、耗时统计
func (i *LoggingInterceptor) UnaryServerInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		start := time.Now()

		// 生成或获取请求ID
		requestID := i.getOrCreateRequestID(ctx)
		ctx = context.WithValue(ctx, requestIDKey{}, requestID)

		// 调用实际处理器
		resp, err := handler(ctx, req)

		// 计算耗时
		duration := time.Since(start)

		// 获取状态码
		code := status.Code(err)

		// 记录日志
		fields := []zap.Field{
			zap.String("request_id", requestID),
			zap.String("method", info.FullMethod),
			zap.Duration("duration", duration),
			zap.String("code", code.String()),
		}

		if err != nil {
			fields = append(fields, zap.Error(err))
			i.logger.Error("gRPC request failed", fields...)
		} else {
			i.logger.Info("gRPC request completed", fields...)
		}

		return resp, err
	}
}

// StreamServerInterceptor 流式RPC服务端拦截器
func (i *LoggingInterceptor) StreamServerInterceptor() grpc.StreamServerInterceptor {
	return func(
		srv interface{},
		ss grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		start := time.Now()

		err := handler(srv, ss)

		duration := time.Since(start)
		code := status.Code(err)

		fields := []zap.Field{
			zap.String("method", info.FullMethod),
			zap.Duration("duration", duration),
			zap.String("code", code.String()),
		}

		if err != nil {
			fields = append(fields, zap.Error(err))
			i.logger.Error("gRPC stream failed", fields...)
		} else {
			i.logger.Info("gRPC stream completed", fields...)
		}

		return err
	}
}

// getOrCreateRequestID 从metadata获取请求ID，如果没有则创建新的
func (i *LoggingInterceptor) getOrCreateRequestID(ctx context.Context) string {
	// 尝试从metadata获取请求ID
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		if values := md.Get("x-request-id"); len(values) > 0 && values[0] != "" {
			return values[0]
		}
	}

	// 生成新的请求ID
	return uuid.New().String()
}

