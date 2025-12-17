// Package gorm 提供数据库连接和初始化
package gorm

import (
	"context"
	"fmt"
	"time"

	"github.com/example/knowledge-base/infrastructure/persistence/gorm/model"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Host            string
	Port            int
	User            string
	Password        string
	Database        string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	LogLevel        string // silent, error, warn, info
}

// NewDatabase 创建数据库连接
func NewDatabase(cfg DatabaseConfig, zapLogger *zap.Logger) (*gorm.DB, error) {
	// 配置GORM日志
	gormLogger := NewGormLogger(zapLogger, getLogLevel(cfg.LogLevel))

	// 构建PostgreSQL连接字符串
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable TimeZone=Asia/Shanghai",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Database)
	dialector := postgres.Open(dsn)

	// 打开数据库连接
	db, err := gorm.Open(dialector, &gorm.Config{
		Logger: gormLogger,
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
		// 命名策略
		NamingStrategy: nil, // 使用默认策略
		// 跳过默认事务（提高性能，但需要手动管理事务）
		SkipDefaultTransaction: false,
	})

	if err != nil {
		return nil, fmt.Errorf("failed to connect database: %w", err)
	}

	// 获取底层 sql.DB
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	// 连接池配置
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	zapLogger.Info("Database connected",
		zap.String("host", cfg.Host),
		zap.Int("port", cfg.Port),
		zap.String("database", cfg.Database),
	)

	return db, nil
}

// AutoMigrate 自动迁移数据库表
// 这是GORM的便捷功能，生产环境建议使用专业的迁移工具
func AutoMigrate(db *gorm.DB, zapLogger *zap.Logger) error {
	zapLogger.Info("Running database migrations...")

	err := db.AutoMigrate(
		&model.KnowledgeBaseDO{},
		&model.DocumentDO{},
		&model.DocumentTagDO{},
	)

	if err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}

	// 创建额外的索引（AutoMigrate可能不会创建的复合索引）
	if err := createIndexes(db); err != nil {
		zapLogger.Warn("Failed to create some indexes", zap.Error(err))
	}

	zapLogger.Info("Database migrations completed")
	return nil
}

// createIndexes 创建额外的索引
func createIndexes(db *gorm.DB) error {
	// 文档的复合索引：知识库ID + 状态
	if err := db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_documents_kb_status 
		ON documents(knowledge_base_id, status)
	`).Error; err != nil {
		return err
	}

	// 文档标签的复合索引
	if err := db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_document_tags_doc_tag 
		ON document_tags(document_id, tag_name)
	`).Error; err != nil {
		return err
	}

	return nil
}

// getLogLevel 获取GORM日志级别
func getLogLevel(level string) logger.LogLevel {
	switch level {
	case "silent":
		return logger.Silent
	case "error":
		return logger.Error
	case "warn":
		return logger.Warn
	case "info":
		return logger.Info
	default:
		return logger.Warn
	}
}

// GormLogger GORM日志适配器，将GORM日志输出到zap
type GormLogger struct {
	zapLogger *zap.Logger
	level     logger.LogLevel
}

// NewGormLogger 创建GORM日志适配器
func NewGormLogger(zapLogger *zap.Logger, level logger.LogLevel) *GormLogger {
	return &GormLogger{
		zapLogger: zapLogger,
		level:     level,
	}
}

// LogMode 设置日志级别
func (l *GormLogger) LogMode(level logger.LogLevel) logger.Interface {
	newLogger := *l
	newLogger.level = level
	return &newLogger
}

// Info 信息日志
func (l *GormLogger) Info(ctx context.Context, msg string, data ...interface{}) {
	if l.level >= logger.Info {
		l.zapLogger.Sugar().Infof(msg, data...)
	}
}

// Warn 警告日志
func (l *GormLogger) Warn(ctx context.Context, msg string, data ...interface{}) {
	if l.level >= logger.Warn {
		l.zapLogger.Sugar().Warnf(msg, data...)
	}
}

// Error 错误日志
func (l *GormLogger) Error(ctx context.Context, msg string, data ...interface{}) {
	if l.level >= logger.Error {
		l.zapLogger.Sugar().Errorf(msg, data...)
	}
}

// Trace SQL追踪日志
func (l *GormLogger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	if l.level <= logger.Silent {
		return
	}

	elapsed := time.Since(begin)
	sql, rows := fc()

	if err != nil && l.level >= logger.Error {
		l.zapLogger.Error("SQL Error",
			zap.Error(err),
			zap.Duration("elapsed", elapsed),
			zap.String("sql", sql),
			zap.Int64("rows", rows),
		)
	} else if elapsed > 200*time.Millisecond && l.level >= logger.Warn {
		l.zapLogger.Warn("Slow SQL",
			zap.Duration("elapsed", elapsed),
			zap.String("sql", sql),
			zap.Int64("rows", rows),
		)
	} else if l.level >= logger.Info {
		l.zapLogger.Debug("SQL",
			zap.Duration("elapsed", elapsed),
			zap.String("sql", sql),
			zap.Int64("rows", rows),
		)
	}
}

