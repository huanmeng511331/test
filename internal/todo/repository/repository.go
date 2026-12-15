// Package repository 定义待办数据的持久化访问。
package repository

import (
	"context"
	"errors"

	"todo-service/internal/todo/model"
)

// ErrDuplicateKey 唯一键冲突（tenant_id + request_id）。
var ErrDuplicateKey = errors.New("duplicate key")

// TodoRepository 待办仓储接口。
type TodoRepository interface {
	// FindByTenantAndRequestID 按租户与请求标识查询待办，不存在时返回 (nil, nil)。
	FindByTenantAndRequestID(ctx context.Context, tenantID int64, requestID string) (*model.TodoItem, error)
	// Insert 插入待办记录，返回主键 ID；唯一键冲突返回 ErrDuplicateKey。
	Insert(ctx context.Context, item *model.TodoItem) (int64, error)
}
