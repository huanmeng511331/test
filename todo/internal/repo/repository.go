package repo

import (
	"context"
	"errors"

	"aiwork/todo/internal/model"
)

// ErrDuplicateKey 表示唯一键冲突。
var ErrDuplicateKey = errors.New("duplicate key")

// ErrNotFound 表示记录不存在。
var ErrNotFound = errors.New("not found")

// TodoTaskRepository 待办事项数据访问接口。
type TodoTaskRepository interface {
	// Insert 写入一条待办事项，成功后回填 task.ID。
	Insert(ctx context.Context, task *model.TodoTask) error
}

// TodoIdempotentRepository 幂等记录数据访问接口。
type TodoIdempotentRepository interface {
	// GetByIdempotentKey 按 (tenantId, userId, requestId) 查询幂等记录，未命中返回 ErrNotFound。
	GetByIdempotentKey(ctx context.Context, tenantID, userID int64, requestID string) (*model.TodoIdempotentRecord, error)
	// Insert 写入幂等记录，唯一键冲突返回 ErrDuplicateKey。
	Insert(ctx context.Context, record *model.TodoIdempotentRecord) error
}

// Transactor 本地事务抽象。
type Transactor interface {
	// WithinTx 在事务内执行 fn，fn 返回错误时回滚。
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}
