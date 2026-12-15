package todo

import "time"

const (
	// MaxTitleLength 事项名称最大长度。
	MaxTitleLength = 128
	// MaxDescriptionLength 事项描述最大长度。
	MaxDescriptionLength = 1024
	// GmtTimeLayout 返回给前端的时间格式，见系分 5.1.2。
	GmtTimeLayout = "2006-01-02 15:04:05"
	// DBTimeout 数据库访问超时时间，见系分 6.3。
	DBTimeout = time.Second
)

// Todo 对应 todo_item 表的实体，保存事项名称与描述。
// 仅用于持久层映射，对外输出统一使用 CreateTodoData，避免直接序列化实体。
type Todo struct {
	ID          int64     `json:"id"`
	TenantID    int64     `json:"tenantId"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	GmtCreate   time.Time `json:"gmtCreate"`
	GmtModified time.Time `json:"gmtModified"`
}

// CreateTodoRequest 新增待办事项请求。
type CreateTodoRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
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
