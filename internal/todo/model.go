// Package todo 实现待办事项模块的「新增待办事项」能力。
package todo

import "time"

const (
	// MaxTitleLength 事项名称最大字符数（字符，非字节）。
	MaxTitleLength = 128
	// MaxDescriptionLength 事项描述最大字符数（字符，非字节）。
	MaxDescriptionLength = 1000

	// IsDeletedNo 逻辑删除标志：未删除。
	IsDeletedNo int8 = 0
	// IsDeletedYes 逻辑删除标志：已删除。
	IsDeletedYes int8 = 1
)

// TodoItemDO 对应 todo_item 表的数据对象。
type TodoItemDO struct {
	ID          int64
	TenantID    int64
	UserID      int64
	Title       string
	Description string
	IsDeleted   int8
	GmtCreate   time.Time
	GmtModified time.Time
}

// Operator 表示登录态解析出的操作人上下文，tenant_id/user_id 只能来自此处。
type Operator struct {
	TenantID int64
	UserID   int64
}

// CreateTodoRequest 新增待办事项的服务层入参。
type CreateTodoRequest struct {
	Title       string
	Description string
	Operator    Operator
}

// CreateTodoResponse 新增待办事项的服务层出参。
type CreateTodoResponse struct {
	ID int64
}
