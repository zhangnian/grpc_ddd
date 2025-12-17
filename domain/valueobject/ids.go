// Package valueobject 定义值对象
// 值对象是没有唯一标识的领域对象，通过其属性值来定义
// 值对象应该是不可变的
package valueobject

// KnowledgeBaseID 知识库ID值对象
type KnowledgeBaseID struct {
	value string
}

// NewKnowledgeBaseID 创建知识库ID
func NewKnowledgeBaseID(id string) KnowledgeBaseID {
	return KnowledgeBaseID{value: id}
}

// String 返回ID字符串
func (id KnowledgeBaseID) String() string {
	return id.value
}

// IsEmpty 检查ID是否为空
func (id KnowledgeBaseID) IsEmpty() bool {
	return id.value == ""
}

// Equals 比较两个ID是否相等
func (id KnowledgeBaseID) Equals(other KnowledgeBaseID) bool {
	return id.value == other.value
}

// DocumentID 文档ID值对象
type DocumentID struct {
	value string
}

// NewDocumentID 创建文档ID
func NewDocumentID(id string) DocumentID {
	return DocumentID{value: id}
}

// String 返回ID字符串
func (id DocumentID) String() string {
	return id.value
}

// IsEmpty 检查ID是否为空
func (id DocumentID) IsEmpty() bool {
	return id.value == ""
}

// Equals 比较两个ID是否相等
func (id DocumentID) Equals(other DocumentID) bool {
	return id.value == other.value
}

// UserID 用户ID值对象
type UserID struct {
	value string
}

// NewUserID 创建用户ID
func NewUserID(id string) UserID {
	return UserID{value: id}
}

// String 返回ID字符串
func (id UserID) String() string {
	return id.value
}

// IsEmpty 检查ID是否为空
func (id UserID) IsEmpty() bool {
	return id.value == ""
}

// Equals 比较两个ID是否相等
func (id UserID) Equals(other UserID) bool {
	return id.value == other.value
}

