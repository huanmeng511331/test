package model

// TodoStatus 待办事项状态。
// 本次最小闭环仅创建，status 恒为待完成。
type TodoStatus int8

const (
	// TodoStatusPending 待完成。
	TodoStatusPending TodoStatus = 0
)

// DeletedFlag 逻辑删除标识。
type DeletedFlag int8

const (
	// NotDeleted 未删除。
	NotDeleted DeletedFlag = 0
	// Deleted 已删除。
	Deleted DeletedFlag = 1
)

// 字段长度与格式约束。
const (
	MaxTaskTitleLen  = 128
	MaxTaskDescLen   = 1024
	MaxRequestIDLen  = 64
	DefaultTenantID  = int64(0)
)

// TodoTask 对应 todo_task 表。
type TodoTask struct {
	ID          int64
	TenantID    int64
	UserID      int64
	TaskTitle   string
	TaskDesc    string
	Status      TodoStatus
	RequestID   string
	IsDeleted   DeletedFlag
}

// TodoIdempotentRecord 对应 todo_idempotent 表。
type TodoIdempotentRecord struct {
	ID        int64
	TenantID  int64
	UserID    int64
	RequestID string
	TaskID    int64
}
