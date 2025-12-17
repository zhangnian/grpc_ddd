# Knowledge Base Service

基于领域驱动设计(DDD)和gRPC的知识库管理系统，用于演示DDD和gRPC服务的规范与最佳实践。

## 项目架构

```
├── api/                          # API定义
│   └── proto/v1/                 # Protocol Buffers 定义
├── application/                  # 应用层
│   ├── dto/                      # 数据传输对象
│   └── service/                  # 应用服务
├── cmd/                          # 程序入口
│   └── server/                   # 服务器主程序
├── domain/                       # 领域层（核心）
│   ├── entity/                   # 实体
│   ├── event/                    # 领域事件
│   ├── repository/               # 仓储接口
│   └── valueobject/              # 值对象
├── infrastructure/               # 基础设施层
│   ├── event/                    # 事件发布器实现（Kafka）
│   └── persistence/              # 持久化实现
│       └── gorm/                 # GORM数据库实现
│           ├── model/            # 数据模型（DO层）
│           └── converter/        # 实体-模型转换器
├── interfaces/                   # 接口层
│   └── grpc/                     # gRPC接口
│       ├── handler/              # 请求处理器
│       ├── interceptor/          # 拦截器
│       ├── pb/                   # 生成的protobuf代码
│       └── server/               # 服务器
└── internal/                     # 内部包
    └── config/                   # 配置管理
```

## DDD分层架构说明

### 1. Domain层（领域层）
领域层是DDD的核心，包含业务逻辑和规则。

- **实体(Entity)**: 具有唯一标识的对象，如`KnowledgeBase`、`Document`
- **值对象(Value Object)**: 通过属性定义的不可变对象，如`Tag`、各种ID类型
- **聚合根(Aggregate Root)**: 聚合的入口点，如`KnowledgeBase`
- **仓储接口(Repository Interface)**: 定义数据访问抽象
- **领域事件(Domain Event)**: 领域中发生的重要事情

### 2. Application层（应用层）
协调领域对象完成用例，不包含业务逻辑。

- **应用服务(Application Service)**: 用例的入口点
- **DTO(Data Transfer Object)**: 层间数据传输
- **命令/查询(Command/Query)**: CQRS模式的体现

### 3. Infrastructure层（基础设施层）
提供技术实现，如数据库、消息队列等。

- **仓储实现**: 实现领域层定义的仓储接口
  - GORM仓储：PostgreSQL数据库实现
- **数据模型(DO)**: 与领域实体分离的数据库模型
- **转换器(Converter)**: 实体与数据模型之间的转换
- **事件发布器**: Kafka事件发布器，实现事件驱动架构

### 4. Interfaces层（接口层）
提供对外接口，如gRPC、REST等。

- **Handler**: 处理请求，转换数据格式
- **Interceptor**: 横切关注点（日志、认证等）

## 设计原则

### 依赖倒置原则(DIP)
- 高层模块不依赖低层模块，都依赖抽象
- 仓储接口在领域层定义，实现在基础设施层

### 聚合设计
- 聚合根保护内部一致性
- 外部只能通过聚合根访问聚合内对象

### 领域事件
- 解耦领域操作和副作用
- 支持最终一致性

## GORM + DDD最佳实践

### 领域实体与数据模型分离
```go
// 领域实体 - 纯业务逻辑，不包含持久化细节
type KnowledgeBase struct {
    id          KnowledgeBaseID
    name        string
    // ...业务方法
}

// 数据模型 - 持久化关注点
type KnowledgeBaseDO struct {
    ID        string         `gorm:"primaryKey"`
    Name      string         `gorm:"type:varchar(100);index"`
    DeletedAt gorm.DeletedAt `gorm:"index"`
}
```

### 转换器模式
- 在仓储层进行实体与数据模型的转换
- 保持领域层纯净，不依赖GORM

### GORM特性应用
- **软删除**: 使用`gorm.DeletedAt`
- **钩子函数**: `BeforeCreate`、`BeforeUpdate`自动处理时间
- **预加载**: `Preload`解决N+1查询问题
- **乐观锁**: 使用`version`字段防止并发冲突
- **批量操作**: `CreateInBatches`提高性能
- **事务**: 确保数据一致性

### 数据库索引策略
- 主键索引：ID字段
- 外键索引：关联字段（KnowledgeBaseID、AuthorID等）
- 查询索引：常用查询字段（Status、CreatedAt等）
- 复合索引：多条件查询（KnowledgeBaseID + Status）

## gRPC最佳实践

### Proto设计
- 使用清晰的命名约定
- 每个方法对应单一职责
- 使用专用的请求/响应消息

### 拦截器链
```go
grpc.ChainUnaryInterceptor(
    recoveryInterceptor,  // 最外层：panic恢复
    loggingInterceptor,   // 日志记录
)
```

### 错误处理
- 使用gRPC标准状态码
- 在接口层统一映射领域错误

## 快速开始

> 📖 详细的启动指南请查看 [QUICKSTART.md](QUICKSTART.md)

### 前置条件
- Go 1.21+
- （可选）PostgreSQL 15+
- （可选）Docker & Docker Compose

### 安装依赖
```bash
go mod download
go mod tidy
```

### 运行服务

**使用Docker Compose（推荐）:**
```bash
# 启动PostgreSQL、Kafka和应用
docker-compose up -d

# 查看日志
docker-compose logs -f app
```

**本地运行（需要先启动PostgreSQL）:**
```bash
# 设置环境变量
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=postgres
export DB_NAME=knowledge_base

# 运行服务
go run cmd/server/main.go
```

### 构建
```bash
make build
```

### 测试
```bash
make test
```

## 配置

通过环境变量配置：

### 服务器配置
| 变量名 | 描述 | 默认值 |
|--------|------|--------|
| GRPC_PORT | gRPC服务端口 | 50051 |
| LOG_LEVEL | 日志级别 | info |
| LOG_JSON | JSON格式日志 | false |

### 数据库配置（PostgreSQL）
| 变量名 | 描述 | 默认值 |
|--------|------|--------|
| DB_HOST | 数据库主机 | localhost |
| DB_PORT | 数据库端口 | 5432 |
| DB_USER | 数据库用户名 | postgres |
| DB_PASSWORD | 数据库密码 | postgres |
| DB_NAME | 数据库名称 | knowledge_base |
| DB_MAX_OPEN_CONNS | 最大连接数 | 25 |
| DB_MAX_IDLE_CONNS | 最大空闲连接数 | 5 |
| DB_LOG_LEVEL | 数据库日志级别 | warn |

### Kafka配置
| 变量名 | 描述 | 默认值 |
|--------|------|--------|
| KAFKA_ENABLED | 是否启用Kafka | false |
| KAFKA_BROKERS | Kafka broker地址（逗号分隔） | localhost:9092 |
| KAFKA_TOPIC | 事件主题名称 | knowledge-base-events |

## API示例

### 使用grpcurl测试

```bash
# 列出服务
grpcurl -plaintext localhost:50051 list

# 创建知识库
grpcurl -plaintext -d '{
  "name": "技术文档库",
  "description": "存储技术相关文档",
  "owner_id": "user-001"
}' localhost:50051 api.v1.KnowledgeBaseService/CreateKnowledgeBase

# 获取知识库
grpcurl -plaintext -d '{"id": "kb-id-here"}' \
  localhost:50051 api.v1.KnowledgeBaseService/GetKnowledgeBase

# 创建文档
grpcurl -plaintext -d '{
  "knowledge_base_id": "kb-id-here",
  "title": "DDD入门指南",
  "content": "领域驱动设计是...",
  "author_id": "user-001",
  "tags": [{"name": "DDD", "color": "#3B82F6"}]
}' localhost:50051 api.v1.DocumentService/CreateDocument

# 搜索文档
grpcurl -plaintext -d '{
  "keyword": "DDD",
  "page": 1,
  "page_size": 10
}' localhost:50051 api.v1.DocumentService/SearchDocuments
```

## 扩展指南

### 添加新的持久化实现

1. 在`infrastructure/persistence/`下创建新目录
2. 实现`repository`包中定义的接口
3. 在`cmd/server/main.go`中替换仓储实现

### 添加新的领域事件

1. 在`domain/event/events.go`中定义事件
2. 在应用服务中发布事件
3. 实现事件处理器（可选）

### 添加认证

1. 创建认证拦截器
2. 添加到拦截器链
3. 从context中提取用户信息

## 文档

- 📖 [系统架构文档](docs/ARCHITECTURE.md) - 整体架构和技术决策
- 🔧 [GORM + DDD 最佳实践](docs/GORM_BEST_PRACTICES.md) - 详细的GORM使用指南
- 📨 [Kafka事件驱动架构](docs/KAFKA_EVENT_DRIVEN.md) - 事件发布和消费指南
- 🗄️ [数据库迁移指南](migrations/README.md) - 生产环境迁移最佳实践
- ⚙️ [项目设置指南](docs/SETUP.md) - 详细的环境配置
- 🚀 [快速开始](QUICKSTART.md) - 5分钟上手指南

## 项目特点

### DDD实践
✅ 清晰的分层架构  
✅ 聚合根设计  
✅ 领域事件  
✅ 领域服务  
✅ 值对象  
✅ 仓储模式  
✅ 依赖倒置  

### GORM实践
✅ 实体与数据模型分离  
✅ 转换器模式  
✅ 软删除  
✅ 乐观锁  
✅ 预加载（避免N+1）  
✅ 批量操作  
✅ 事务管理  
✅ 索引优化  

### gRPC实践
✅ Proto最佳设计  
✅ 拦截器链  
✅ 错误映射  
✅ 服务反射  
✅ 上下文传递  

### Kafka事件驱动
✅ 异步事件发布  
✅ 事件顺序保证  
✅ 可靠性保障  
✅ 事件溯源支持  
✅ 多消费者模式  

## License

MIT

