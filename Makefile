.PHONY: all build run clean test proto lint

# 变量
APP_NAME := knowledge-base
BUILD_DIR := build
MAIN_PATH := cmd/server/main.go

# Go 命令
GO := go
GOFMT := gofmt
GOLINT := golangci-lint

# 默认目标
all: build

# 构建
build:
	@echo "Building $(APP_NAME)..."
	@mkdir -p $(BUILD_DIR)
	$(GO) build -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_PATH)
	@echo "Build complete: $(BUILD_DIR)/$(APP_NAME)"

# 运行
run:
	@echo "Running $(APP_NAME)..."
	$(GO) run $(MAIN_PATH)

# 清理
clean:
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)
	@echo "Clean complete"

# 测试
test:
	@echo "Running tests..."
	$(GO) test -v -race ./...

# 测试覆盖率
test-coverage:
	@echo "Running tests with coverage..."
	$(GO) test -v -race -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

# 生成 Proto 文件
proto:
	@echo "Generating proto files..."
	buf generate
	@echo "Proto generation complete"

# 代码格式化
fmt:
	@echo "Formatting code..."
	$(GOFMT) -w .
	@echo "Format complete"

# 代码检查
lint:
	@echo "Linting code..."
	$(GOLINT) run ./...
	@echo "Lint complete"

# 下载依赖
deps:
	@echo "Downloading dependencies..."
	$(GO) mod download
	$(GO) mod tidy
	@echo "Dependencies updated"

# Docker
docker-build:
	@echo "Building Docker image..."
	docker build -t knowledge-base:latest .

docker-up:
	@echo "Starting services with Docker Compose..."
	docker-compose up -d

docker-down:
	@echo "Stopping services..."
	docker-compose down

docker-logs:
	@echo "Showing logs..."
	docker-compose logs -f app

# 数据库
db-migrate:
	@echo "Running database migrations..."
	@# 这里可以集成专业的迁移工具
	@echo "Please use golang-migrate or goose for production migrations"

db-reset:
	@echo "Resetting database..."
	@echo "Please manually drop and recreate the PostgreSQL database"

# Kafka
kafka-create-topic:
	@echo "Creating Kafka topic..."
	docker exec -it knowledge-base-kafka \
		kafka-topics --create \
		--bootstrap-server localhost:9092 \
		--topic knowledge-base-events \
		--partitions 3 \
		--replication-factor 1

kafka-list-topics:
	@echo "Listing Kafka topics..."
	docker exec -it knowledge-base-kafka \
		kafka-topics --list \
		--bootstrap-server localhost:9092

kafka-consume:
	@echo "Consuming events from Kafka..."
	docker exec -it knowledge-base-kafka \
		kafka-console-consumer \
		--bootstrap-server localhost:9092 \
		--topic knowledge-base-events \
		--from-beginning

# 帮助
help:
	@echo "Available targets:"
	@echo "  build              - Build the application"
	@echo "  run                - Run the application"
	@echo "  clean              - Clean build artifacts"
	@echo "  test               - Run tests"
	@echo "  test-coverage      - Run tests with coverage"
	@echo "  proto              - Generate proto files"
	@echo "  fmt                - Format code"
	@echo "  lint               - Lint code"
	@echo "  deps               - Download dependencies"
	@echo "  docker-build       - Build Docker image"
	@echo "  docker-up          - Start services with Docker Compose"
	@echo "  docker-down        - Stop services"
	@echo "  docker-logs        - Show application logs"
	@echo "  db-migrate         - Run database migrations"
	@echo "  db-reset           - Reset PostgreSQL database"
	@echo "  kafka-create-topic - Create Kafka topic"
	@echo "  kafka-list-topics  - List Kafka topics"
	@echo "  kafka-consume      - Consume events from Kafka"
	@echo "  help               - Show this help"

