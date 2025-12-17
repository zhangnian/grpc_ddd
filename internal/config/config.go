// Package config 提供配置管理
package config

import (
	"os"
	"strconv"
	"strings"
)

// Config 应用配置
type Config struct {
	Server   ServerConfig
	Log      LogConfig
	Database DatabaseConfig
	Kafka    KafkaConfig
}

// ServerConfig 服务器配置
type ServerConfig struct {
	GRPCPort        int  // gRPC 端口
	EnableReflection bool // 是否启用反射（生产环境建议禁用）
}

// LogConfig 日志配置
type LogConfig struct {
	Level string
	JSON  bool
}

// DatabaseConfig 数据库配置（PostgreSQL）
type DatabaseConfig struct {
	Host         string
	Port         int
	User         string
	Password     string
	Database     string
	MaxOpenConns int
	MaxIdleConns int
	LogLevel     string
}

// KafkaConfig Kafka配置
type KafkaConfig struct {
	Enabled bool     // 是否启用Kafka
	Brokers []string // Broker地址列表
	Topic   string   // 事件主题
}

// Load 加载配置
// 优先从环境变量读取，否则使用默认值
func Load() *Config {
	return &Config{
		Server: ServerConfig{
			GRPCPort:        getEnvInt("GRPC_PORT", 50051),
			EnableReflection: getEnvBool("GRPC_ENABLE_REFLECTION", false),
		},
		Log: LogConfig{
			Level: getEnvString("LOG_LEVEL", "info"),
			JSON:  getEnvBool("LOG_JSON", false),
		},
		Database: DatabaseConfig{
			Host:         getEnvString("DB_HOST", "localhost"),
			Port:         getEnvInt("DB_PORT", 5432),
			User:         getEnvString("DB_USER", "postgres"),
			Password:     getEnvString("DB_PASSWORD", "postgres"),
			Database:     getEnvString("DB_NAME", "knowledge_base"),
			MaxOpenConns: getEnvInt("DB_MAX_OPEN_CONNS", 25),
			MaxIdleConns: getEnvInt("DB_MAX_IDLE_CONNS", 5),
			LogLevel:     getEnvString("DB_LOG_LEVEL", "warn"),
		},
		Kafka: KafkaConfig{
			Enabled: getEnvBool("KAFKA_ENABLED", false),
			Brokers: getEnvStringSlice("KAFKA_BROKERS", []string{"localhost:9092"}),
			Topic:   getEnvString("KAFKA_TOPIC", "knowledge-base-events"),
		},
	}
}

// getEnvString 获取字符串环境变量
func getEnvString(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvInt 获取整数环境变量
func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// getEnvBool 获取布尔环境变量
func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}

// getEnvStringSlice 获取字符串数组环境变量（逗号分隔）
func getEnvStringSlice(key string, defaultValue []string) []string {
	if value := os.Getenv(key); value != "" {
		// 分割逗号分隔的字符串
		parts := make([]string, 0)
		for _, part := range strings.Split(value, ",") {
			trimmed := strings.TrimSpace(part)
			if trimmed != "" {
				parts = append(parts, trimmed)
			}
		}
		if len(parts) > 0 {
			return parts
		}
	}
	return defaultValue
}

