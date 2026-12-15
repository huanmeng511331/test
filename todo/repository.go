package todo

import "context"

// TodoRepository 持久化接口，对应系分 S03/S04。
type TodoRepository interface {
	// Insert 写入待办记录并返回自增主键，唯一键冲突时返回 ErrDuplicateKey。
	Insert(ctx context.Context, entity *TodoItem) (int64, error)
	// SelectByUserAndRequestId 按租户+用户+幂等键查询记录，不存在时返回 nil, nil。
	SelectByUserAndRequestId(ctx context.Context, tenantID, userID, clientRequestID string) (*TodoItem, error)
}
