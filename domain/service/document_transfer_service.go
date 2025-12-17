// Package service 定义领域服务
// 领域服务是无状态的服务，用于封装不属于任何特定实体的领域逻辑
// 与应用服务的区别：领域服务包含业务逻辑，应用服务只协调领域对象
package service

import (
	"errors"

	"github.com/example/knowledge-base/domain/entity"
	"github.com/example/knowledge-base/domain/valueobject"
)

// DocumentTransferService 文档转移领域服务
// 当操作涉及多个聚合根且包含业务逻辑时，使用领域服务
type DocumentTransferService struct{}

// NewDocumentTransferService 创建文档转移服务
func NewDocumentTransferService() *DocumentTransferService {
	return &DocumentTransferService{}
}

// TransferResult 转移结果
type TransferResult struct {
	TransferredCount int
	SkippedCount     int
	Errors           []error
}

var (
	ErrCannotTransferToSameKB = errors.New("cannot transfer document to the same knowledge base")
	ErrSourceKBEmpty          = errors.New("source knowledge base has no documents")
)

// TransferDocuments 将文档从一个知识库转移到另一个
// 这是一个领域服务的示例：
// 1. 涉及多个聚合根（两个知识库）
// 2. 包含业务规则（不能转移到同一知识库、只转移已发布文档等）
// 3. 是无状态的
func (s *DocumentTransferService) TransferDocuments(
	source *entity.KnowledgeBase,
	target *entity.KnowledgeBase,
	onlyPublished bool,
) (*TransferResult, error) {
	// 业务规则：不能转移到同一知识库
	if source.ID().Equals(target.ID()) {
		return nil, ErrCannotTransferToSameKB
	}

	sourceDocs := source.Documents()
	if len(sourceDocs) == 0 {
		return nil, ErrSourceKBEmpty
	}

	result := &TransferResult{
		Errors: make([]error, 0),
	}

	for _, doc := range sourceDocs {
		// 业务规则：如果指定只转移已发布文档
		if onlyPublished && !doc.IsPublished() {
			result.SkippedCount++
			continue
		}

		// 创建新文档（在目标知识库中）
		newDoc, err := entity.NewDocument(
			target.ID(),
			doc.Title(),
			doc.Content(),
			doc.Author(),
		)
		if err != nil {
			result.Errors = append(result.Errors, err)
			continue
		}

		// 复制标签
		for _, tag := range doc.Tags() {
			newDoc.AddTag(tag)
		}

		// 如果原文档已发布，新文档也发布
		if doc.IsPublished() {
			_ = newDoc.Publish()
		}

		// 添加到目标知识库
		if err := target.AddDocument(newDoc); err != nil {
			result.Errors = append(result.Errors, err)
			continue
		}

		// 从源知识库移除
		if err := source.RemoveDocument(doc.ID()); err != nil {
			result.Errors = append(result.Errors, err)
			continue
		}

		result.TransferredCount++
	}

	return result, nil
}

// CanTransfer 检查是否可以转移
// 这也是领域服务的职责：封装复杂的业务规则验证
func (s *DocumentTransferService) CanTransfer(
	source *entity.KnowledgeBase,
	target *entity.KnowledgeBase,
	docID valueobject.DocumentID,
) error {
	if source.ID().Equals(target.ID()) {
		return ErrCannotTransferToSameKB
	}

	_, err := source.FindDocument(docID)
	if err != nil {
		return err
	}

	return nil
}

