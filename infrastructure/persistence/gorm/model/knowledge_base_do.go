// Package model 定义数据模型（Data Object）
// DO层与领域实体分离，是DDD + GORM的最佳实践：
// 1. 领域实体关注业务逻辑，不包含持久化细节
// 2. 数据模型关注持久化，包含数据库表结构和标签
// 3. 在仓储层进行双向转换
package model

import (
	"time"

	"gorm.io/gorm"
)

// KnowledgeBaseDO 知识库数据模型
// DO (Data Object) 命名约定，区分领域实体
type KnowledgeBaseDO struct {
	ID          string         `gorm:"primaryKey;type:varchar(36);comment:知识库ID"`
	Name        string         `gorm:"type:varchar(100);not null;index;comment:知识库名称"`
	Description string         `gorm:"type:text;comment:描述"`
	OwnerID     string         `gorm:"type:varchar(36);not null;index;comment:所有者ID"`
	Version     int            `gorm:"default:1;comment:版本号"`
	CreatedAt   time.Time      `gorm:"index;comment:创建时间"`
	UpdatedAt   time.Time      `gorm:"comment:更新时间"`
	DeletedAt   gorm.DeletedAt `gorm:"index;comment:删除时间"` // 软删除
}

// TableName 指定表名
func (KnowledgeBaseDO) TableName() string {
	return "knowledge_bases"
}

// DocumentDO 文档数据模型
type DocumentDO struct {
	ID              string         `gorm:"primaryKey;type:varchar(36);comment:文档ID"`
	KnowledgeBaseID string         `gorm:"type:varchar(36);not null;index;comment:所属知识库ID"`
	Title           string         `gorm:"type:varchar(200);not null;index;comment:标题"`
	Content         string         `gorm:"type:text;comment:内容"`
	Status          string         `gorm:"type:varchar(20);not null;default:'draft';index;comment:状态"`
	AuthorID        string         `gorm:"type:varchar(36);not null;index;comment:作者ID"`
	CreatedAt       time.Time      `gorm:"index;comment:创建时间"`
	UpdatedAt       time.Time      `gorm:"comment:更新时间"`
	DeletedAt       gorm.DeletedAt `gorm:"index;comment:删除时间"` // 软删除

	// 关联
	Tags []*DocumentTagDO `gorm:"foreignKey:DocumentID;constraint:OnDelete:CASCADE"`
}

// TableName 指定表名
func (DocumentDO) TableName() string {
	return "documents"
}

// DocumentTagDO 文档标签关联表
// 使用独立表存储标签，支持标签的灵活查询和统计
type DocumentTagDO struct {
	ID         uint      `gorm:"primaryKey;autoIncrement"`
	DocumentID string    `gorm:"type:varchar(36);not null;index;comment:文档ID"`
	TagName    string    `gorm:"type:varchar(50);not null;index;comment:标签名称"`
	TagColor   string    `gorm:"type:varchar(20);comment:标签颜色"`
	CreatedAt  time.Time `gorm:"comment:创建时间"`
}

// TableName 指定表名
func (DocumentTagDO) TableName() string {
	return "document_tags"
}

// BeforeCreate GORM钩子：创建前自动设置时间
func (kb *KnowledgeBaseDO) BeforeCreate(tx *gorm.DB) error {
	if kb.CreatedAt.IsZero() {
		kb.CreatedAt = time.Now()
	}
	if kb.UpdatedAt.IsZero() {
		kb.UpdatedAt = time.Now()
	}
	return nil
}

// BeforeCreate 文档创建前钩子
func (d *DocumentDO) BeforeCreate(tx *gorm.DB) error {
	if d.CreatedAt.IsZero() {
		d.CreatedAt = time.Now()
	}
	if d.UpdatedAt.IsZero() {
		d.UpdatedAt = time.Now()
	}
	if d.Status == "" {
		d.Status = "draft"
	}
	return nil
}

// BeforeUpdate 更新前钩子
func (kb *KnowledgeBaseDO) BeforeUpdate(tx *gorm.DB) error {
	kb.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate 文档更新前钩子
func (d *DocumentDO) BeforeUpdate(tx *gorm.DB) error {
	d.UpdatedAt = time.Now()
	return nil
}

