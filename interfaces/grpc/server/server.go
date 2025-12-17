// Package server 提供gRPC服务器实现
package server

import (
	"fmt"
	"net"
	"time"

	"github.com/example/knowledge-base/application/service"
	"github.com/example/knowledge-base/interfaces/grpc/handler"
	"github.com/example/knowledge-base/interfaces/grpc/interceptor"
	"github.com/example/knowledge-base/interfaces/grpc/pb"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/reflection"
)

// GRPCServer gRPC服务器
type GRPCServer struct {
	server *grpc.Server
	port   int
	logger *zap.Logger
}

// Config 服务器配置
type Config struct {
	Port            int
	EnableReflection bool
}

// NewGRPCServer 创建gRPC服务器
func NewGRPCServer(
	cfg Config,
	kbService *service.KnowledgeBaseService,
	docService *service.DocumentService,
	logger *zap.Logger,
) *GRPCServer {
	// 创建拦截器
	loggingInterceptor := interceptor.NewLoggingInterceptor(logger)
	recoveryInterceptor := interceptor.NewRecoveryInterceptor(logger)

	// 创建gRPC服务器，配置拦截器链和服务器选项
	// 注意：拦截器的顺序很重要，recovery应该在最外层
	server := grpc.NewServer(
		// 拦截器链
		grpc.ChainUnaryInterceptor(
			recoveryInterceptor.UnaryServerInterceptor(),
			loggingInterceptor.UnaryServerInterceptor(),
		),
		grpc.ChainStreamInterceptor(
			recoveryInterceptor.StreamServerInterceptor(),
			loggingInterceptor.StreamServerInterceptor(),
		),
		// 消息大小限制（4MB）
		grpc.MaxRecvMsgSize(4*1024*1024),
		grpc.MaxSendMsgSize(4*1024*1024),
		// Keepalive 配置
		grpc.KeepaliveParams(keepalive.ServerParameters{
			MaxConnectionIdle:     15 * time.Minute,
			MaxConnectionAge:      30 * time.Minute,
			MaxConnectionAgeGrace: 5 * time.Second,
			Time:                  5 * time.Second,
			Timeout:               1 * time.Second,
		}),
		grpc.KeepaliveEnforcementPolicy(keepalive.EnforcementPolicy{
			MinTime:             5 * time.Second,
			PermitWithoutStream: true,
		}),
	)

	// 注册服务
	kbHandler := handler.NewKnowledgeBaseHandler(kbService)
	docHandler := handler.NewDocumentHandler(docService)

	pb.RegisterKnowledgeBaseServiceServer(server, kbHandler)
	pb.RegisterDocumentServiceServer(server, docHandler)

	// 根据配置启用反射（方便调试，生产环境建议禁用）
	if cfg.EnableReflection {
		reflection.Register(server)
		logger.Info("gRPC reflection enabled")
	}

	return &GRPCServer{
		server: server,
		port:   cfg.Port,
		logger: logger,
	}
}

// Start 启动服务器
func (s *GRPCServer) Start() error {
	addr := fmt.Sprintf(":%d", s.port)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", addr, err)
	}

	s.logger.Info("gRPC server starting",
		zap.Int("port", s.port),
	)

	return s.server.Serve(listener)
}

// Stop 优雅停止服务器
func (s *GRPCServer) Stop() {
	s.logger.Info("gRPC server stopping...")
	s.server.GracefulStop()
	s.logger.Info("gRPC server stopped")
}

// GetGRPCServer 获取底层gRPC服务器（用于测试）
func (s *GRPCServer) GetGRPCServer() *grpc.Server {
	return s.server
}

