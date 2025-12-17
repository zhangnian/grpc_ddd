// Package event 提供事件发布器的基础设施实现
package event

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/example/knowledge-base/domain/event"
	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

// KafkaEventPublisher Kafka事件发布器
// 将领域事件发布到Kafka，实现事件驱动架构
type KafkaEventPublisher struct {
	writer *kafka.Writer
	logger *zap.Logger
}

// KafkaConfig Kafka配置
type KafkaConfig struct {
	Brokers []string      // Kafka broker地址列表
	Topic   string        // 事件主题
	Timeout time.Duration // 发送超时
}

// NewKafkaEventPublisher 创建Kafka事件发布器
func NewKafkaEventPublisher(cfg KafkaConfig, logger *zap.Logger) *KafkaEventPublisher {
	writer := &kafka.Writer{
		Addr:         kafka.TCP(cfg.Brokers...),
		Topic:        cfg.Topic,
		Balancer:     &kafka.LeastBytes{}, // 负载均衡策略
		BatchSize:    1,                   // 批量大小
		RequiredAcks: kafka.RequireOne,    // 确认级别
		WriteTimeout: cfg.Timeout,
		// 异步发送，提高性能
		Async: false,
	}

	logger.Info("Kafka event publisher initialized",
		zap.Strings("brokers", cfg.Brokers),
		zap.String("topic", cfg.Topic),
	)

	return &KafkaEventPublisher{
		writer: writer,
		logger: logger,
	}
}

// 确保实现了接口
var _ event.EventPublisher = (*KafkaEventPublisher)(nil)

// Publish 发布事件到Kafka
func (p *KafkaEventPublisher) Publish(evt event.DomainEvent) error {
	// 序列化事件为JSON
	eventData, err := p.serializeEvent(evt)
	if err != nil {
		p.logger.Error("Failed to serialize event",
			zap.String("event_name", evt.EventName()),
			zap.Error(err),
		)
		return fmt.Errorf("failed to serialize event: %w", err)
	}

	// 创建Kafka消息
	msg := kafka.Message{
		Key:   []byte(evt.EventName()), // 使用事件名作为key，保证同类事件的顺序
		Value: eventData,
		Time:  evt.OccurredAt(),
		Headers: []kafka.Header{
			{Key: "event_name", Value: []byte(evt.EventName())},
			{Key: "occurred_at", Value: []byte(evt.OccurredAt().Format(time.RFC3339))},
		},
	}

	// 发送到Kafka
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err = p.writer.WriteMessages(ctx, msg)
	if err != nil {
		p.logger.Error("Failed to publish event to Kafka",
			zap.String("event_name", evt.EventName()),
			zap.Error(err),
		)
		return fmt.Errorf("failed to publish event: %w", err)
	}

	p.logger.Info("Domain event published to Kafka",
		zap.String("event_name", evt.EventName()),
		zap.Time("occurred_at", evt.OccurredAt()),
	)

	return nil
}

// Close 关闭Kafka连接
func (p *KafkaEventPublisher) Close() error {
	p.logger.Info("Closing Kafka event publisher...")
	return p.writer.Close()
}

// serializeEvent 序列化事件
func (p *KafkaEventPublisher) serializeEvent(evt event.DomainEvent) ([]byte, error) {
	// 创建通用事件包装
	envelope := map[string]interface{}{
		"event_name":  evt.EventName(),
		"occurred_at": evt.OccurredAt(),
		"data":        evt,
	}

	return json.Marshal(envelope)
}

// NoOpEventPublisher 空操作事件发布器（用于测试）
type NoOpEventPublisher struct {
	logger *zap.Logger
}

// NewNoOpEventPublisher 创建空操作事件发布器
func NewNoOpEventPublisher(logger *zap.Logger) *NoOpEventPublisher {
	return &NoOpEventPublisher{
		logger: logger,
	}
}

// 确保实现了接口
var _ event.EventPublisher = (*NoOpEventPublisher)(nil)

// Publish 空发布实现（仅记录日志）
func (p *NoOpEventPublisher) Publish(evt event.DomainEvent) error {
	p.logger.Debug("Event published (no-op)",
		zap.String("event_name", evt.EventName()),
		zap.Time("occurred_at", evt.OccurredAt()),
	)
	return nil
}

// Close 关闭（无操作）
func (p *NoOpEventPublisher) Close() error {
	return nil
}
