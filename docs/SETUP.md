# 项目设置指南

## 初次设置

### 1. 初始化Go模块

```bash
# 下载依赖
go mod download

# 整理依赖并生成go.sum
go mod tidy
```

这将下载所有必需的依赖包并生成 `go.sum` 文件。

### 2. 选择数据库

#### PostgreSQL数据库

**安装PostgreSQL:**

使用Docker（推荐）:
```bash
docker run -d \
  --name knowledge-base-postgres \
  -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=knowledge_base \
  -p 5432:5432 \
  postgres:15-alpine
```

或使用Docker Compose:
```bash
docker-compose up -d postgres
```

**配置:**
```bash
export DB_DRIVER=postgres
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=postgres
export DB_NAME=knowledge_base
```

### 3. 运行服务

```bash
# 方式1: 直接运行
go run cmd/server/main.go

# 方式2: 先构建再运行
go build -o knowledge-base cmd/server/main.go
./knowledge-base

# 方式3: 使用Makefile
make build
./build/knowledge-base
```

### 4. 验证服务

```bash
# 安装grpcurl
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest

# 列出服务
grpcurl -plaintext localhost:50051 list

# 应该看到：
# api.v1.DocumentService
# api.v1.KnowledgeBaseService
# grpc.reflection.v1alpha.ServerReflection
```

## IDE设置

### VS Code

推荐安装以下扩展：
- Go (官方)
- vscode-proto3 (Protocol Buffers支持)
- PostgreSQL扩展（查看PostgreSQL数据库）

创建 `.vscode/settings.json`:
```json
{
    "go.useLanguageServer": true,
    "go.lintTool": "golangci-lint",
    "go.lintOnSave": "package",
    "go.formatTool": "gofmt",
    "files.exclude": {
        "**/*.db": false
    }
}
```

### GoLand / IntelliJ IDEA

1. 打开项目
2. IDE会自动识别Go模块
3. 等待依赖下载完成
4. 配置运行配置：
   - Main file: `cmd/server/main.go`
   - Working directory: 项目根目录

## Proto文件生成（可选）

如果修改了 `.proto` 文件，需要重新生成代码：

### 使用Buf（推荐）

```bash
# 安装buf
go install github.com/bufbuild/buf/cmd/buf@latest

# 生成代码
buf generate
```

### 使用protoc

```bash
# 安装protoc和插件
# 访问 https://grpc.io/docs/protoc-installation/

# 生成代码
protoc --go_out=. --go-grpc_out=. \
  api/proto/v1/*.proto
```

## 数据库迁移

### 开发环境

自动迁移（启动时自动创建表）:
```go
// 在 cmd/server/main.go 中已启用
gormrepo.AutoMigrate(db, logger)
```

### 生产环境

使用专业迁移工具：

```bash
# 安装golang-migrate
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# 执行迁移
migrate -path migrations \
  -database "postgres://postgres:postgres@localhost:5432/knowledge_base?sslmode=disable" \
  up
```

## 环境变量

创建 `.env` 文件（Git已忽略）:

```bash
# 复制模板
cp env.example .env

# 编辑配置
vim .env
```

加载环境变量：
```bash
# Linux/Mac
export $(cat .env | xargs)

# 或使用direnv
direnv allow
```

## 常用命令

```bash
# 开发
make run          # 运行应用
make test         # 运行测试
make fmt          # 格式化代码

# 构建
make build        # 构建应用

# Docker
make docker-build # 构建镜像
make docker-up    # 启动服务
make docker-down  # 停止服务

# 数据库
make db-reset     # 重置PostgreSQL数据库（需要手动操作）

# 清理
make clean        # 清理构建产物
```

## 故障排查

### 问题：找不到包
```bash
# 清理缓存重新下载
go clean -modcache
go mod download
go mod tidy
```

### 问题：端口冲突
```bash
# 查看占用端口的进程
# Linux/Mac
lsof -i :50051

# Windows
netstat -ano | findstr :50051

# 修改端口
export GRPC_PORT=50052
```

### 问题：数据库连接失败
```bash
# 检查PostgreSQL状态
docker ps | grep postgres

# 查看日志
docker logs knowledge-base-postgres

# 进入容器
docker exec -it knowledge-base-postgres psql -U postgres
```

### 问题：GORM错误
```bash
# 启用调试日志
export DB_LOG_LEVEL=info
export LOG_LEVEL=debug

# 查看SQL语句
go run cmd/server/main.go
```

## 性能优化

### 数据库连接池
```bash
export DB_MAX_OPEN_CONNS=50
export DB_MAX_IDLE_CONNS=10
```

### 日志级别
```bash
# 生产环境
export LOG_LEVEL=warn
export LOG_JSON=true

# 开发环境
export LOG_LEVEL=debug
export LOG_JSON=false
```

## 安全建议

1. **不要提交敏感信息**
   - `.env` 文件已在 `.gitignore` 中
   - 使用环境变量存储密码

2. **生产环境配置**
   - 修改默认密码
   - 使用强密码
   - 启用SSL/TLS

3. **数据库安全**
   - 限制数据库访问IP
   - 定期备份
   - 使用最小权限原则

## 下一步

- ✅ 服务已启动
- 📖 阅读 [QUICKSTART.md](../QUICKSTART.md)
- 📚 学习 [GORM最佳实践](GORM_BEST_PRACTICES.md)
- 🚀 开始开发你的功能

