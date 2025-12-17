# 系统架构文档

## 整体架构

```
┌─────────────────────────────────────────────────────────────┐
│                         gRPC Client                          │
└──────────────────────────┬──────────────────────────────────┘
                           │ gRPC Protocol
┌──────────────────────────▼──────────────────────────────────┐
│                    Interfaces Layer                          │
│  ┌─────────────┐  ┌──────────────┐  ┌──────────────┐       │
│  │   Handler   │  │ Interceptor  │  │  gRPC Server │       │
│  │  (gRPC)     │  │  (Logging,   │  │              │       │
│  │             │  │   Recovery)  │  │              │       │
│  └─────────────┘  └──────────────┘  └──────────────┘       │
└──────────────────────────┬──────────────────────────────────┘
                           │ DTO
┌──────────────────────────▼──────────────────────────────────┐
│                   Application Layer                          │
│  ┌──────────────────────────────────────────────────┐       │
│  │         Application Services                     │       │
│  │  - KnowledgeBaseService                          │       │
│  │  - DocumentService                               │       │
│  └──────────────────────────────────────────────────┘       │
└──────────────────────────┬──────────────────────────────────┘
                           │ Commands / Queries
┌──────────────────────────▼──────────────────────────────────┐
│                      Domain Layer                            │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐      │
│  │   Entities   │  │Value Objects │  │Domain Events │      │
│  │- KB (Root)   │  │- IDs, Tags   │  │- Created     │      │
│  │- Document    │  │              │  │- Published   │      │
│  └──────────────┘  └──────────────┘  └──────────────┘      │
│  ┌──────────────┐  ┌──────────────┐                        │
│  │   Services   │  │ Repositories │                        │
│  │- Transfer    │  │  (Interface) │                        │
│  └──────────────┘  └──────────────┘                        │
└──────────────────────────┬──────────────────────────────────┘
                           │ Repository Interface
┌──────────────────────────▼──────────────────────────────────┐
│                 Infrastructure Layer                         │
│  ┌──────────────────────┐  ┌──────────────────────┐         │
│  │   GORM Repository    │  │  Kafka Publisher     │         │
│  │  ┌────────────────┐  │  │  ┌────────────────┐ │         │
│  │  │ DO Model       │  │  │  │ Event Message  │ │         │
│  │  │ Converter      │  │  │  │ Serialization  │ │         │
│  │  └────────────────┘  │  │  └────────────────┘ │         │
│  └──────────┬───────────┘  └──────────┬───────────┘         │
└─────────────┼──────────────────────────┼───────────────────┘
              │                          │
              ▼                          ▼
    ┌──────────────────┐      ┌──────────────────┐
    │   PostgreSQL     │      │      Kafka       │
    │   (Database)     │      │    (Events)      │
    └──────────────────┘      └──────────────────┘
```

## 技术栈

### 核心框架
- **Go 1.21+**: 编程语言
- **gRPC**: RPC框架
- **Protocol Buffers**: 接口定义语言

### 数据存储
- **GORM**: ORM框架
- **PostgreSQL**: 数据库

### 消息队列
- **Kafka**: 事件流平台
- **kafka-go**: Kafka Go客户端

### 日志和监控
- **Zap**: 结构化日志
- **gRPC Interceptor**: 请求追踪

## 分层职责

### 1. Interfaces Layer（接口层）

**职责**: 提供外部接口，处理协议转换

**组件**:
- **Handler**: 处理gRPC请求，转换DTO
- **Interceptor**: 横切关注点（日志、恢复、认证）
- **Error Mapper**: 错误映射

**最佳实践**:
- 不包含业务逻辑
- 只做数据转换
- 统一错误处理

### 2. Application Layer（应用层）

**职责**: 协调领域对象完成用例

**组件**:
- **Application Services**: 用例实现
- **DTO**: 数据传输对象
- **Commands/Queries**: CQRS模式

**最佳实践**:
- 编排领域对象
- 事务边界
- 发布领域事件

### 3. Domain Layer（领域层）

**职责**: 核心业务逻辑

**组件**:
- **Entities**: 有标识的领域对象
- **Aggregates**: 聚合根（KnowledgeBase）
- **Value Objects**: 不可变值对象
- **Domain Services**: 跨聚合的业务逻辑
- **Domain Events**: 领域事件
- **Repository Interfaces**: 仓储接口定义

**最佳实践**:
- 充血模型（行为在实体中）
- 不依赖外部框架
- 保护聚合边界

### 4. Infrastructure Layer（基础设施层）

**职责**: 提供技术实现

**组件**:
- **GORM Repository**: 仓储实现
- **DO Models**: 数据库模型
- **Converters**: 实体-模型转换
- **Kafka Publisher**: 事件发布器
- **Database**: 数据库连接管理

**最佳实践**:
- 实现领域接口
- 隔离技术细节
- 可替换实现

## 数据流

### 创建知识库流程

```
1. gRPC Client 发送请求
   ↓
2. Handler 接收并验证
   ↓
3. 转换为 Command (DTO)
   ↓
4. Application Service 处理
   ↓
5. 创建 Entity (领域逻辑)
   ↓
6. Repository 保存
   ↓
7. GORM 转换为 DO
   ↓
8. PostgreSQL 持久化
   ↓
9. 发布领域事件
   ↓
10. Kafka 发送事件
    ↓
11. 返回 DTO
    ↓
12. Handler 转换为 Proto
    ↓
13. gRPC Response
```

### 事件驱动流程

```
领域操作
   ↓
创建领域事件
   ↓
Application Service 发布事件
   ↓
Kafka Publisher 序列化
   ↓
发送到 Kafka Topic
   ↓
Event Consumers 消费
   ├─> 邮件通知
   ├─> 搜索索引
   ├─> 数据分析
   └─> 审计日志
```

## 依赖方向

```
Interfaces ──→ Application ──→ Domain
                    ↓              ↑
            Infrastructure ────────┘
```

**核心原则**: 依赖倒置
- 高层模块不依赖低层模块
- Infrastructure实现Domain定义的接口

## 聚合设计

### KnowledgeBase聚合

```
KnowledgeBase (Root)
├── id: KnowledgeBaseID
├── name: string
├── description: string
├── owner: UserID
├── documents: []Document
├── version: int
└── 行为:
    ├── Rename()
    ├── UpdateDescription()
    ├── AddDocument()
    └── RemoveDocument()
```

### 聚合边界

- **一致性边界**: 聚合内部强一致性
- **事务边界**: 一个事务只修改一个聚合
- **加载策略**: 惰性加载文档列表

## 事件设计

### 事件类型

1. **KnowledgeBaseCreated**
   - 知识库创建后发布
   - 用于通知、审计

2. **DocumentPublished**
   - 文档发布后发布
   - 用于搜索索引、通知

3. **KnowledgeBaseDeleted**
   - 知识库删除后发布
   - 用于清理相关数据

### 事件格式

```json
{
  "event_name": "knowledge_base.created",
  "occurred_at": "2024-01-01T12:00:00Z",
  "data": {
    "knowledge_base_id": "uuid",
    "name": "技术文档库",
    "owner_id": "user-001"
  }
}
```

## 安全考虑

### 1. gRPC层
- TLS加密（生产环境）
- 认证拦截器
- 限流

### 2. 数据层
- SQL注入防护（GORM参数化查询）
- 连接池管理
- 敏感数据加密

### 3. 事件层
- 事件不包含敏感信息
- Kafka ACL权限控制

## 性能优化

### 1. 数据库
- 索引优化
- 连接池配置
- 预加载关联数据
- 批量操作

### 2. gRPC
- 连接复用
- 流式传输（大数据）
- 压缩

### 3. Kafka
- 批量发送
- 异步发布
- 分区策略

## 可扩展性

### 水平扩展
- gRPC服务无状态
- 数据库读写分离
- Kafka分区

### 功能扩展
- 新增聚合：独立模块
- 新增事件消费者：独立服务
- 新增接口：HTTP/WebSocket

## 监控和运维

### 日志
- 结构化日志（Zap）
- 请求追踪
- 错误堆栈

### 指标
- gRPC请求量/延迟
- 数据库连接池
- Kafka消息积压

### 健康检查
- gRPC健康检查
- 数据库连接检查
- Kafka连接检查

## 测试策略

### 单元测试
- 领域层：纯业务逻辑
- 应用层：Mock仓储

### 集成测试
- 仓储层：使用PostgreSQL（Docker）
- gRPC层：使用TestServer

### E2E测试
- Docker Compose启动所有服务
- gRPC客户端测试

## 部署架构

### 开发环境
```
Developer Machine
├── PostgreSQL (Docker)
└── gRPC Server (本地运行)
```

### 生产环境
```
Load Balancer
    ↓
gRPC Servers (多实例)
    ├─→ PostgreSQL (主从)
    └─→ Kafka Cluster
```

## 技术决策记录

### 为什么选择gRPC？
- 高性能：protobuf序列化
- 强类型：编译时检查
- 多语言支持

### 为什么选择GORM？
- 活跃社区
- 功能完整
- 与领域层解耦（通过DO层）

### 为什么选择Kafka？
- 高吞吐量
- 持久化事件
- 多消费者支持

### 为什么DO层与Entity分离？
- 领域层纯净
- 技术无关
- 易于测试
- 可替换持久化方案

