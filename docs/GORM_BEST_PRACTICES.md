# GORM + DDD 最佳实践指南

本文档详细说明如何在DDD架构中使用GORM，遵循最佳实践。

## 核心原则

### 1. 领域实体与数据模型分离

**为什么要分离？**
- 领域实体专注于业务逻辑，不应包含持久化细节
- 数据模型专注于持久化，包含数据库特定的标签和字段
- 两者解耦，便于独立演进

**示例：**

```go
// domain/entity/knowledge_base.go - 领域实体
type KnowledgeBase struct {
    id          valueobject.KnowledgeBaseID  // 值对象
    name        string
    owner       valueobject.UserID
    createdAt   time.Time
}

func (kb *KnowledgeBase) Rename(name string) error {
    // 业务规则验证
    if name == "" {
        return ErrNameEmpty
    }
    kb.name = name
    return nil
}

// infrastructure/persistence/gorm/model/knowledge_base_do.go - 数据模型
type KnowledgeBaseDO struct {
    ID        string         `gorm:"primaryKey;type:varchar(36)"`
    Name      string         `gorm:"type:varchar(100);not null;index"`
    OwnerID   string         `gorm:"type:varchar(36);not null;index"`
    Version   int            `gorm:"default:1"`
    CreatedAt time.Time      `gorm:"index"`
    DeletedAt gorm.DeletedAt `gorm:"index"`  // GORM软删除
}

func (KnowledgeBaseDO) TableName() string {
    return "knowledge_bases"
}
```

### 2. 转换器模式

在仓储层进行实体与数据模型的转换：

```go
// infrastructure/persistence/gorm/converter/converter.go
func KnowledgeBaseToDO(entity *entity.KnowledgeBase) *model.KnowledgeBaseDO {
    return &model.KnowledgeBaseDO{
        ID:      entity.ID().String(),
        Name:    entity.Name(),
        OwnerID: entity.Owner().String(),
        // ...
    }
}

func KnowledgeBaseFromDO(do *model.KnowledgeBaseDO) *entity.KnowledgeBase {
    return entity.ReconstructKnowledgeBase(
        valueobject.NewKnowledgeBaseID(do.ID),
        do.Name,
        valueobject.NewUserID(do.OwnerID),
        // ...
    )
}
```

### 3. 仓储实现

```go
// infrastructure/persistence/gorm/knowledge_base_repository.go
type KnowledgeBaseRepository struct {
    db *gorm.DB
}

func (r *KnowledgeBaseRepository) Save(ctx context.Context, kb *entity.KnowledgeBase) error {
    do := converter.KnowledgeBaseToDO(kb)
    
    return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
        // 使用 Upsert 逻辑
        return tx.Save(do).Error
    })
}
```

## GORM特性的DDD应用

### 1. 软删除

```go
type KnowledgeBaseDO struct {
    DeletedAt gorm.DeletedAt `gorm:"index"`
}
```

好处：
- 数据安全，可恢复
- 保留历史记录
- 对业务层透明

### 2. 钩子函数

```go
func (kb *KnowledgeBaseDO) BeforeCreate(tx *gorm.DB) error {
    if kb.CreatedAt.IsZero() {
        kb.CreatedAt = time.Now()
    }
    return nil
}

func (kb *KnowledgeBaseDO) BeforeUpdate(tx *gorm.DB) error {
    kb.UpdatedAt = time.Now()
    return nil
}
```

好处：
- 自动化时间戳管理
- 数据验证
- 审计日志

### 3. 预加载（解决N+1问题）

```go
func (r *DocumentRepository) FindByID(ctx context.Context, id valueobject.DocumentID) (*entity.Document, error) {
    var do model.DocumentDO
    err := r.db.WithContext(ctx).
        Preload("Tags").  // 预加载标签，避免N+1查询
        Where("id = ?", id.String()).
        First(&do).Error
    
    return converter.DocumentFromDO(&do, do.Tags), nil
}
```

### 4. 乐观锁

```go
type KnowledgeBaseDO struct {
    Version int `gorm:"default:1"`
}

// 更新时检查版本
result := tx.Model(&KnowledgeBaseDO{}).
    Where("id = ? AND version = ?", id, oldVersion).
    Updates(map[string]interface{}{
        "name":    newName,
        "version": newVersion,
    })

if result.RowsAffected == 0 {
    return errors.New("optimistic lock: entity was modified")
}
```

### 5. 批量操作

```go
func (r *DocumentRepository) BatchCreate(ctx context.Context, docs []*entity.Document) error {
    docDOs := make([]*model.DocumentDO, len(docs))
    for i, doc := range docs {
        docDOs[i], _ = converter.DocumentToDO(doc)
    }
    
    // 批量插入，每批100条
    return r.db.WithContext(ctx).CreateInBatches(docDOs, 100).Error
}
```

### 6. 事务

```go
func (r *KnowledgeBaseRepository) Delete(ctx context.Context, id valueobject.KnowledgeBaseID) error {
    return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
        // 删除知识库
        if err := tx.Delete(&model.KnowledgeBaseDO{}, "id = ?", id.String()).Error; err != nil {
            return err
        }
        
        // 删除关联文档
        if err := tx.Delete(&model.DocumentDO{}, "knowledge_base_id = ?", id.String()).Error; err != nil {
            return err
        }
        
        return nil
    })
}
```

## 索引策略

### 1. 主键索引
```go
type KnowledgeBaseDO struct {
    ID string `gorm:"primaryKey;type:varchar(36)"`
}
```

### 2. 普通索引
```go
type KnowledgeBaseDO struct {
    Name      string    `gorm:"index"`
    CreatedAt time.Time `gorm:"index"`
}
```

### 3. 唯一索引
```go
type UserDO struct {
    Email string `gorm:"uniqueIndex"`
}
```

### 4. 复合索引
```go
type DocumentDO struct {
    KnowledgeBaseID string `gorm:"index:idx_kb_status,priority:1"`
    Status          string `gorm:"index:idx_kb_status,priority:2"`
}
```

### 5. 手动创建索引
```go
func createIndexes(db *gorm.DB) error {
    return db.Exec(`
        CREATE INDEX IF NOT EXISTS idx_documents_kb_status 
        ON documents(knowledge_base_id, status)
    `).Error
}
```

## 查询优化

### 1. 使用索引
```go
// 好：使用索引字段
db.Where("owner_id = ?", ownerID).Find(&dos)

// 差：使用非索引字段
db.Where("description LIKE ?", "%keyword%").Find(&dos)
```

### 2. 只查询需要的字段
```go
// 好：只查询ID
db.Model(&DocumentDO{}).Select("id").Where("status = ?", "published").Find(&ids)

// 差：查询所有字段
db.Where("status = ?", "published").Find(&docs)
```

### 3. 分页查询
```go
db.Offset(offset).Limit(limit).Find(&dos)
```

### 4. 计数优化
```go
// 好：只计数
db.Model(&DocumentDO{}).Where("status = ?", "published").Count(&total)

// 差：查询后计数
db.Where("status = ?", "published").Find(&docs)
total = len(docs)
```

## 测试策略

### 1. 使用PostgreSQL进行测试
```go
func setupTestDB() *gorm.DB {
    dsn := "host=localhost user=postgres password=postgres dbname=test_db sslmode=disable"
    db, _ := gorm.Open(postgres.Open(dsn), &gorm.Config{})
    AutoMigrate(db)
    return db
}
```

或者使用Docker启动测试数据库：
```bash
docker run -d --name test-postgres \
  -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=test_db \
  -p 5433:5432 \
  postgres:15-alpine
```

### 2. 事务回滚测试
```go
func TestRepository(t *testing.T) {
    db := setupTestDB()
    tx := db.Begin()
    defer tx.Rollback()
    
    repo := NewRepository(tx)
    // 测试...
}
```

### 3. Mock仓储
```go
type MockRepository struct {
    mock.Mock
}

func (m *MockRepository) Save(ctx context.Context, entity *Entity) error {
    args := m.Called(ctx, entity)
    return args.Error(0)
}
```

## 性能优化

### 1. 连接池配置
```go
sqlDB, _ := db.DB()
sqlDB.SetMaxOpenConns(25)
sqlDB.SetMaxIdleConns(5)
sqlDB.SetConnMaxLifetime(1 * time.Hour)
```

### 2. 预编译语句
```go
stmt := db.Session(&gorm.Session{PrepareStmt: true})
```

### 3. 批量操作
使用`CreateInBatches`而不是循环`Create`

### 4. 避免N+1查询
使用`Preload`预加载关联数据

## 迁移策略

### 开发环境
使用AutoMigrate快速迭代：
```go
db.AutoMigrate(&KnowledgeBaseDO{}, &DocumentDO{})
```

### 生产环境
使用专业迁移工具（golang-migrate、goose）：
```bash
migrate -path migrations -database $DB_URL up
```

## 常见陷阱

### 1. 忘记使用WithContext
```go
// 错误
db.Find(&dos)

// 正确
db.WithContext(ctx).Find(&dos)
```

### 2. 在领域层使用GORM
```go
// 错误：领域实体依赖GORM
type KnowledgeBase struct {
    gorm.Model  // ❌
}

// 正确：领域实体独立
type KnowledgeBase struct {
    id        KnowledgeBaseID
    createdAt time.Time
}
```

### 3. 没有处理软删除
```go
// 查询包含软删除的记录
db.Unscoped().Find(&dos)

// 永久删除
db.Unscoped().Delete(&do)
```

## 总结

遵循以上最佳实践，可以：
- ✅ 保持领域层纯净
- ✅ 提高代码可测试性
- ✅ 优化数据库性能
- ✅ 便于维护和扩展

