package todo

import "time"

const (
	// MaxTitleLength 事项名称最大长度。
	MaxTitleLength = 128
	// MaxDescriptionLength 事项描述最大长度。
	MaxDescriptionLength = 1024
)

// Todo 对应 todo_item 表的实体，保存事项名称与描述。
type Todo struct {
	ID          int64
	TenantID    int64
	Title       string
	Description string
	GmtCreate   time.Time
	GmtModified time.Time
}

// CreateTodoRequest 新增待办事项请求。
type CreateTodoRequest struct {
	Title       string
	Description string
}

// CreateTodoResponse 新增待办事项返回结果。
type CreateTodoResponse struct {
	ID          int64
	Title       string
	Description string
	GmtCreate   string
}

// TenantContext 登录态上下文，tenant_id 仅取自登录态。
type TenantContext struct {
	TenantID int64
}
