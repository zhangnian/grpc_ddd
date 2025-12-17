# Kafka事件驱动架构指南

本文档介绍如何在DDD架构中使用Kafka实现事件驱动架构。

## 架构概述

```
领域层
  └── 领域事件定义（Domain Events）
           ↓
基础设施层
  └── Kafka事件发布器（Event Publisher）
           ↓
        Kafka集群
           ↓
     事件消费者（Event Consumers）
```

## Kafka事件发布器

### 特点

1. **异步发布**: 不阻塞主业务流程
2. **可靠性**: 使用Kafka的持久化机制
3. **顺序性**: 使用事件名作为key保证同类事件顺序
4. **可追溯**: 所有事件都被持久化存储

### 配置

```bash
# 启用Kafka
export KAFKA_ENABLED=true

# Kafka broker地址
export KAFKA_BROKERS=localhost:9092

# 或者多个broker（高可用）
export KAFKA_BROKERS=kafka1:9092,kafka2:9092,kafka3:9092

# 事件主题
export KAFKA_TOPIC=knowledge-base-events
```

### 事件格式

发送到Kafka的事件使用JSON格式：

```json
{
  "event_name": "knowledge_base.created",
  "occurred_at": "2024-01-01T12:00:00Z",
  "data": {
    "knowledge_base_id": "kb-123",
    "name": "技术文档库",
    "owner_id": "user-001"
  }
}
```

### Kafka消息结构

- **Key**: 事件名称（保证同类事件顺序）
- **Value**: JSON格式的事件数据
- **Headers**: 
  - `event_name`: 事件名称
  - `occurred_at`: 事件发生时间

## 领域事件

### 已定义的事件

1. **KnowledgeBaseCreated** - 知识库创建
   ```go
   type KnowledgeBaseCreated struct {
       KnowledgeBaseID valueobject.KnowledgeBaseID
       Name            string
       OwnerID         valueobject.UserID
   }
   ```

2. **KnowledgeBaseDeleted** - 知识库删除
   ```go
   type KnowledgeBaseDeleted struct {
       KnowledgeBaseID valueobject.KnowledgeBaseID
   }
   ```

3. **DocumentCreated** - 文档创建
   ```go
   type DocumentCreated struct {
       DocumentID      valueobject.DocumentID
       KnowledgeBaseID valueobject.KnowledgeBaseID
       Title           string
       AuthorID        valueobject.UserID
   }
   ```

4. **DocumentPublished** - 文档发布
   ```go
   type DocumentPublished struct {
       DocumentID      valueobject.DocumentID
       KnowledgeBaseID valueobject.KnowledgeBaseID
   }
   ```

## 创建事件消费者

### 示例：日志消费者

```go
package consumer

import (
    "context"
    "encoding/json"
    "github.com/segmentio/kafka-go"
    "go.uber.org/zap"
)

type EventLogger struct {
    reader *kafka.Reader
    logger *zap.Logger
}

func NewEventLogger(brokers []string, topic string, logger *zap.Logger) *EventLogger {
    reader := kafka.NewReader(kafka.ReaderConfig{
        Brokers: brokers,
        Topic:   topic,
        GroupID: "event-logger",
        MinBytes: 10e3, // 10KB
        MaxBytes: 10e6, // 10MB
    })

    return &EventLogger{
        reader: reader,
        logger: logger,
    }
}

func (el *EventLogger) Start(ctx context.Context) {
    for {
        msg, err := el.reader.ReadMessage(ctx)
        if err != nil {
            el.logger.Error("Failed to read message", zap.Error(err))
            continue
        }

        var event map[string]interface{}
        if err := json.Unmarshal(msg.Value, &event); err != nil {
            el.logger.Error("Failed to unmarshal event", zap.Error(err))
            continue
        }

        el.logger.Info("Event received",
            zap.String("event_name", event["event_name"].(string)),
            zap.Any("data", event["data"]),
        )
    }
}

func (el *EventLogger) Close() error {
    return el.reader.Close()
}
```

### 示例：邮件通知消费者

```go
type EmailNotifier struct {
    reader      *kafka.Reader
    emailClient EmailClient
    logger      *zap.Logger
}

func (en *EmailNotifier) Start(ctx context.Context) {
    for {
        msg, err := en.reader.ReadMessage(ctx)
        if err != nil {
            continue
        }

        var event map[string]interface{}
        json.Unmarshal(msg.Value, &event)

        eventName := event["event_name"].(string)
        
        switch eventName {
        case "knowledge_base.created":
            en.sendKnowledgeBaseCreatedEmail(event)
        case "document.published":
            en.sendDocumentPublishedEmail(event)
        }
    }
}
```

## 最佳实践

### 1. 事件设计

✅ **应该做的**:
- 事件名使用过去时态（Created, Updated, Deleted）
- 事件包含足够的信息供消费者使用
- 事件不可变（已发布的事件不修改）
- 事件有明确的业务含义

❌ **不应该做的**:
- 事件包含敏感信息（密码、token）
- 事件过大（>1MB）
- 事件名模糊不清

### 2. 发布策略

```go
// ✅ 在应用服务中发布事件
func (s *KnowledgeBaseService) Create(ctx context.Context, cmd dto.CreateKnowledgeBaseCommand) (*dto.KnowledgeBaseDTO, error) {
    kb, err := entity.NewKnowledgeBase(cmd.Name, cmd.Description, cmd.OwnerID)
    if err != nil {
        return nil, err
    }

    if err := s.kbRepo.Save(ctx, kb); err != nil {
        return nil, err
    }

    // 发布事件
    if s.eventPublisher != nil {
        evt := event.NewKnowledgeBaseCreated(kb.ID(), kb.Name(), kb.Owner())
        _ = s.eventPublisher.Publish(evt)
    }

    return dto.FromKnowledgeBaseEntity(kb), nil
}
```

### 3. 幂等性

消费者必须是幂等的：

```go
func (c *Consumer) ProcessEvent(event Event) error {
    // 检查事件是否已处理
    if c.isProcessed(event.ID) {
        return nil // 跳过重复事件
    }

    // 处理事件
    if err := c.process(event); err != nil {
        return err
    }

    // 标记为已处理
    c.markAsProcessed(event.ID)
    return nil
}
```

### 4. 错误处理

```go
func (c *Consumer) ProcessWithRetry(event Event) error {
    maxRetries := 3
    for i := 0; i < maxRetries; i++ {
        if err := c.process(event); err == nil {
            return nil
        }
        time.Sleep(time.Second * time.Duration(i+1))
    }
    
    // 发送到死信队列
    c.sendToDeadLetterQueue(event)
    return nil
}
```

### 5. 监控

```go
// 使用Prometheus监控
eventPublished := prometheus.NewCounterVec(
    prometheus.CounterOpts{
        Name: "events_published_total",
        Help: "Total number of events published",
    },
    []string{"event_name"},
)

eventPublishDuration := prometheus.NewHistogramVec(
    prometheus.HistogramOpts{
        Name: "event_publish_duration_seconds",
        Help: "Duration of event publishing",
    },
    []string{"event_name"},
)
```

## 本地开发

### 启动Kafka（Docker）

```bash
# 使用docker-compose
docker-compose up -d zookeeper kafka

# 等待Kafka启动
docker-compose logs -f kafka
```

### 创建主题

```bash
# 创建事件主题
docker exec -it knowledge-base-kafka \
  kafka-topics --create \
    --bootstrap-server localhost:9092 \
    --topic knowledge-base-events \
    --partitions 3 \
    --replication-factor 1
```

### 查看事件

```bash
# 消费事件
docker exec -it knowledge-base-kafka \
  kafka-console-consumer \
    --bootstrap-server localhost:9092 \
    --topic knowledge-base-events \
    --from-beginning
```

### 发送测试事件

```bash
# 手动发送事件
docker exec -it knowledge-base-kafka \
  kafka-console-producer \
    --bootstrap-server localhost:9092 \
    --topic knowledge-base-events
```

## 生产部署

### Kafka集群配置

```yaml
# 高可用配置
KAFKA_BROKERS: kafka1:9092,kafka2:9092,kafka3:9092
KAFKA_TOPIC: knowledge-base-events

# 性能配置
KAFKA_BATCH_SIZE: 100
KAFKA_LINGER_MS: 10
KAFKA_COMPRESSION: snappy
```

### 主题配置

```bash
# 创建生产主题
kafka-topics --create \
  --bootstrap-server kafka:9092 \
  --topic knowledge-base-events \
  --partitions 10 \
  --replication-factor 3 \
  --config retention.ms=604800000 \
  --config segment.ms=86400000
```

### 消费者组

为不同的用途创建不同的消费者组：

- `email-notifier` - 邮件通知
- `search-indexer` - 搜索引擎索引
- `analytics` - 数据分析
- `audit-logger` - 审计日志

## 故障排查

### 检查Kafka状态

```bash
# 查看主题
kafka-topics --bootstrap-server localhost:9092 --list

# 查看消费者组
kafka-consumer-groups --bootstrap-server localhost:9092 --list

# 查看消费者组详情
kafka-consumer-groups --bootstrap-server localhost:9092 \
  --group event-logger --describe
```

### 常见问题

1. **连接失败**
   - 检查Kafka是否运行：`docker ps | grep kafka`
   - 检查网络：`telnet localhost 9092`

2. **事件未发送**
   - 检查KAFKA_ENABLED是否为true
   - 查看应用日志：`grep "Failed to publish event" app.log`

3. **消费者延迟**
   - 增加分区数
   - 增加消费者实例
   - 优化处理逻辑

## 扩展阅读

- [Kafka官方文档](https://kafka.apache.org/documentation/)
- [事件驱动架构模式](https://martinfowler.com/articles/201701-event-driven.html)
- [DDD与事件溯源](https://www.eventstore.com/event-sourcing)

