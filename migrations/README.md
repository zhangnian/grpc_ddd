# 数据库迁移

## 开发环境

在开发环境中，可以使用GORM的AutoMigrate功能：

```go
gormrepo.AutoMigrate(db, logger)
```

这会自动创建表和索引，方便快速迭代。

## 生产环境

生产环境建议使用专业的迁移工具，不依赖AutoMigrate：

### 使用 golang-migrate

```bash
# 安装
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# 创建迁移
migrate create -ext sql -dir migrations -seq add_users_table

# 执行迁移
migrate -path migrations -database "postgres://user:pass@localhost:5432/dbname?sslmode=disable" up

# 回滚
migrate -path migrations -database "postgres://user:pass@localhost:5432/dbname?sslmode=disable" down
```

### 使用 goose

```bash
# 安装
go install github.com/pressly/goose/v3/cmd/goose@latest

# 执行迁移
goose -dir migrations postgres "user=postgres password=postgres dbname=knowledge_base sslmode=disable" up

# 回滚
goose -dir migrations postgres "user=postgres password=postgres dbname=knowledge_base sslmode=disable" down
```

## 迁移最佳实践

1. **只向前迁移**: 生产环境避免回滚，通过新的迁移修复
2. **版本控制**: 迁移文件纳入版本控制
3. **测试**: 在测试环境充分测试后再应用到生产
4. **备份**: 执行迁移前备份数据库
5. **原子性**: 每个迁移文件应该是原子的
6. **命名**: 使用描述性的迁移文件名
7. **文档**: 重要的迁移添加注释说明

## DDD + 迁移

在DDD架构中，迁移工具应该在Infrastructure层：

```
infrastructure/
  persistence/
    gorm/
      migrations/     # 迁移文件
        001_xxx.sql
        002_xxx.sql
```

保持领域层与数据库无关。

