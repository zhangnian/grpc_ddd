package valueobject

import (
	"errors"
	"strings"
)

// Tag 标签值对象
// 值对象是不可变的，通过值来比较相等性
type Tag struct {
	name  string
	color string
}

var (
	ErrTagNameEmpty   = errors.New("tag name cannot be empty")
	ErrTagNameTooLong = errors.New("tag name too long (max 50 characters)")
)

// NewTag 创建标签
func NewTag(name, color string) (Tag, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Tag{}, ErrTagNameEmpty
	}
	if len(name) > 50 {
		return Tag{}, ErrTagNameTooLong
	}

	if color == "" {
		color = "#6B7280" // 默认灰色
	}

	return Tag{
		name:  name,
		color: color,
	}, nil
}

// Name 获取标签名称
func (t Tag) Name() string {
	return t.name
}

// Color 获取标签颜色
func (t Tag) Color() string {
	return t.color
}

// Equals 比较两个标签是否相等（值对象通过值比较）
func (t Tag) Equals(other Tag) bool {
	return t.name == other.name && t.color == other.color
}

// String 返回标签字符串表示
func (t Tag) String() string {
	return t.name
}

