# 快速开始指南

本指南帮助您快速启动知识库管理系统。

## 前置条件

- Go 1.21+
- （可选）PostgreSQL 15+
- （可选）Docker & Docker Compose

## 方法1：使用Docker Compose（推荐）

一键启动所有服务（PostgreSQL、Kafka、应用）。

```bash
# 1. 克隆项目
cd grpc_ddd

# 2. 下载依赖
go mod download
go mod tidy

# 3. 启动所有服务
docker-compose up -d

# 4. 查看日志
docker-compose logs -f app
```

服务将在 `localhost:50051` 启动。

> 📝 **注意**: 默认情况下Kafka事件发布是关闭的，只会在日志中记录事件。

## 方法2：本地运行（需要手动启动PostgreSQL）

如果不想使用Docker Compose，可以手动启动PostgreSQL。

```bash
# 1. 启动PostgreSQL
docker run -d \
  --name postgres \
  -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=knowledge_base \
  -p 5432:5432 \
  postgres:15-alpine

# 2. 配置环境变量
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=postgres
export DB_NAME=knowledge_base

# 3. 运行服务
go run cmd/server/main.go
```

## 启用Kafka事件发布

### 使用Docker Compose（自动启用）

Docker Compose会自动配置Kafka，应用服务默认启用Kafka事件发布。

```bash
# 启动所有服务（包括Kafka）
docker-compose up -d

# 查看Kafka事件
make kafka-consume
```

### 本地运行（手动启用）

```bash
# 1. 启动Kafka和Zookeeper
docker-compose up -d zookeeper kafka

# 2. 等待Kafka启动完成
docker-compose logs -f kafka

# 3. 启用Kafka并运行应用
export KAFKA_ENABLED=true
export KAFKA_BROKERS=localhost:9092
export KAFKA_TOPIC=knowledge-base-events
go run cmd/server/main.go

# 4. 在另一个终端消费事件
make kafka-consume
```

### 测试事件发布

```bash
# 创建知识库，会触发事件
grpcurl -plaintext -d '{
  "name": "测试知识库",
  "description": "测试事件发布",
  "owner_id": "user-001"
}' localhost:50051 api.v1.KnowledgeBaseService/CreateKnowledgeBase

# 在kafka-consume终端会看到事件：
# {
#   "event_name": "knowledge_base.created",
#   "occurred_at": "2024-01-01T12:00:00Z",
#   "data": {...}
# }
```

## 验证安装

### 使用grpcurl测试

```bash
# 安装grpcurl（如果未安装）
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest

# 列出所有服务
grpcurl -plaintext localhost:50051 list

# 输出应包含：
# api.v1.KnowledgeBaseService
# api.v1.DocumentService

# 创建知识库
grpcurl -plaintext -d '{
  "name": "我的第一个知识库",
  "description": "测试知识库",
  "owner_id": "user-001"
}' localhost:50051 api.v1.KnowledgeBaseService/CreateKnowledgeBase

# 列出知识库
grpcurl -plaintext -d '{
  "page": 1,
  "page_size": 10
}' localhost:50051 api.v1.KnowledgeBaseService/ListKnowledgeBases
```

## 配置选项

创建 `.env` 文件（参考 `env.example`）：

```bash
# 复制示例配置
cp env.example .env

# 编辑配置
vim .env
```

### PostgreSQL配置
```env
DB_DRIVER=postgres
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=knowledge_base
```

## 常见问题

### Q: 依赖下载失败
```bash
# 设置GOPROXY
export GOPROXY=https://goproxy.cn,direct
go mod download
```

### Q: 端口已被占用
```bash
# 修改端口
export GRPC_PORT=50052
go run cmd/server/main.go
```

### Q: 数据库连接失败
```bash
# 检查PostgreSQL是否运行
docker ps | grep postgres

# 查看日志
docker logs postgres

# 测试连接
psql -h localhost -U postgres -d knowledge_base
```

### Q: 如何清空数据
```bash
# PostgreSQL
docker exec -it knowledge-base-postgres psql -U postgres -c "DROP DATABASE knowledge_base; CREATE DATABASE knowledge_base;"
```

## 下一步

- 阅读 [README.md](README.md) 了解项目架构
- 查看 [GORM最佳实践](docs/GORM_BEST_PRACTICES.md)
- 浏览 [API示例](README.md#api示例)
- 学习 [扩展指南](README.md#扩展指南)

## 开发工具推荐

### gRPC客户端
- [grpcurl](https://github.com/fullstorydev/grpcurl) - 命令行工具
- [BloomRPC](https://github.com/bloomrpc/bloomrpc) - GUI工具
- [Postman](https://www.postman.com/) - 支持gRPC

### 数据库工具
- [DBeaver](https://dbeaver.io/) - 通用数据库客户端
- [pgAdmin](https://www.pgadmin.org/) - PostgreSQL专用

## 技术支持

遇到问题？
1. 查看日志：`LOG_LEVEL=debug go run cmd/server/main.go`
2. 阅读文档：`docs/` 目录
3. 提交Issue：GitHub Issues

