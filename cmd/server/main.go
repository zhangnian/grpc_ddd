// Package main 是应用程序入口
// 负责组装各层组件并启动服务
package main

import (
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/example/knowledge-base/application/service"
	domainevent "github.com/example/knowledge-base/domain/event"
	infraevent "github.com/example/knowledge-base/infrastructure/event"
	gormrepo "github.com/example/knowledge-base/infrastructure/persistence/gorm"
	"github.com/example/knowledge-base/interfaces/grpc/server"
	"github.com/example/knowledge-base/internal/config"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func main() {
	// 加载配置
	cfg := config.Load()

	// 初始化日志
	logger := initLogger(cfg.Log)
	defer logger.Sync()

	logger.Info("Starting Knowledge Base Service",
		zap.Int("grpc_port", cfg.Server.GRPCPort),
	)

	// ========================================
	// 依赖注入 - 组装各层组件
	// 遵循依赖倒置原则：高层模块不依赖低层模块
	// ========================================

	// 基础设施层 - 数据库连接（PostgreSQL）
	db, err := gormrepo.NewDatabase(gormrepo.DatabaseConfig{
		Host:            cfg.Database.Host,
		Port:            cfg.Database.Port,
		User:            cfg.Database.User,
		Password:        cfg.Database.Password,
		Database:        cfg.Database.Database,
		MaxOpenConns:    cfg.Database.MaxOpenConns,
		MaxIdleConns:    cfg.Database.MaxIdleConns,
		ConnMaxLifetime: 1 * time.Hour,
		LogLevel:        cfg.Database.LogLevel,
	}, logger)
	if err != nil {
		logger.Fatal("Failed to connect database", zap.Error(err))
	}

	// 自动迁移数据库表
	if err := gormrepo.AutoMigrate(db, logger); err != nil {
		logger.Fatal("Failed to migrate database", zap.Error(err))
	}

	// 基础设施层 - GORM仓储实现
	kbRepo := gormrepo.NewKnowledgeBaseRepository(db)
	docRepo := gormrepo.NewDocumentRepository(db)

	// 基础设施层 - 事件发布器
	var eventPublisher domainevent.EventPublisher
	if cfg.Kafka.Enabled {
		// 使用Kafka事件发布器
		eventPublisher = infraevent.NewKafkaEventPublisher(
			infraevent.KafkaConfig{
				Brokers: cfg.Kafka.Brokers,
				Topic:   cfg.Kafka.Topic,
				Timeout: 10 * time.Second,
			},
			logger,
		)
		logger.Info("Using Kafka event publisher")
	} else {
		// 使用NoOp事件发布器（仅记录日志）
		eventPublisher = infraevent.NewNoOpEventPublisher(logger)
		logger.Info("Using NoOp event publisher (Kafka disabled)")
	}

	// 应用层 - 应用服务
	kbService := service.NewKnowledgeBaseService(kbRepo, docRepo, eventPublisher, logger)
	docService := service.NewDocumentService(docRepo, kbRepo, eventPublisher, logger)

	// 接口层 - gRPC服务器
	grpcServer := server.NewGRPCServer(
		server.Config{
			Port:             cfg.Server.GRPCPort,
			EnableReflection: cfg.Server.EnableReflection,
		},
		kbService,
		docService,
		logger,
	)

	// ========================================
	// 启动服务器
	// ========================================

	// 在goroutine中启动服务器
	errChan := make(chan error, 1)
	go func() {
		if err := grpcServer.Start(); err != nil {
			errChan <- err
		}
	}()

	// ========================================
	// 优雅退出
	// ========================================

	// 监听系统信号
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errChan:
		logger.Fatal("Server error", zap.Error(err))
	case sig := <-sigChan:
		logger.Info("Received signal, shutting down...", zap.String("signal", sig.String()))

		// 停止gRPC服务器
		grpcServer.Stop()

		// 关闭Kafka事件发布器
		if kafkaPublisher, ok := eventPublisher.(*infraevent.KafkaEventPublisher); ok {
			if err := kafkaPublisher.Close(); err != nil {
				logger.Error("Failed to close Kafka publisher", zap.Error(err))
			} else {
				logger.Info("Kafka publisher closed")
			}
		}

		// 关闭数据库连接
		sqlDB, err := db.DB()
		if err == nil {
			if err := sqlDB.Close(); err != nil {
				logger.Error("Failed to close database", zap.Error(err))
			} else {
				logger.Info("Database connection closed")
			}
		}
	}

	logger.Info("Server exited")
}

// initLogger 初始化日志
func initLogger(cfg config.LogConfig) *zap.Logger {
	var zapCfg zap.Config

	if cfg.JSON {
		zapCfg = zap.NewProductionConfig()
	} else {
		zapCfg = zap.NewDevelopmentConfig()
		zapCfg.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	}

	// 设置日志级别
	switch cfg.Level {
	case "debug":
		zapCfg.Level = zap.NewAtomicLevelAt(zap.DebugLevel)
	case "info":
		zapCfg.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
	case "warn":
		zapCfg.Level = zap.NewAtomicLevelAt(zap.WarnLevel)
	case "error":
		zapCfg.Level = zap.NewAtomicLevelAt(zap.ErrorLevel)
	default:
		zapCfg.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
	}

	logger, err := zapCfg.Build()
	if err != nil {
		panic(err)
	}

	return logger
}
