package todo

import "time"

// 默认租户与状态常量。对应系分 5.1.1.2 枚举定义。
const (
	DefaultTenantID     = "default"
	TodoStatusPending   = int8(0)
	TodoStatusCompleted = int8(1)
	DeleteFlagNormal    = int8(0)
	DeleteFlagDeleted   = int8(1)
)

// 字段长度上限。对应系分假设 A04 与业务规则 R02~R05。
const (
	MaxItemNameLen       = 100
	MaxDescriptionLen    = 1000
	MaxClientRequestLen  = 64
	LogDescriptionMaxLen = 64
)

// TimeLayout 接口返回的时间格式，对应 W01 出参 data.gmtCreate。
const TimeLayout = "2006-01-02 15:04:05"

// TodoItem 待办事项实体，对应表 biz_todo_item。
type TodoItem struct {
	ID              int64
	TenantID        string
	UserID          string
	ItemName        string
	Description     string
	Status          int8
	ClientRequestID string
	IsDeleted       int8
	GmtCreate       time.Time
	GmtModified     time.Time
}

// CreateTodoRequest 新增待办入参（W01）。
type CreateTodoRequest struct {
	ItemName        string `json:"itemName"`
	Description     string `json:"description"`
	ClientRequestID string `json:"clientRequestId"`
}

// TodoItemDTO 新增待办出参业务数据。
type TodoItemDTO struct {
	ID          int64  `json:"id"`
	ItemName    string `json:"itemName"`
	Description string `json:"description"`
	Status      int    `json:"status"`
	GmtCreate   string `json:"gmtCreate"`
}

// UserContext 登录态上下文，由网关透传，创建人仅取自此处（规则 R01/R07）。
type UserContext struct {
	TenantID string
	UserID   string
}
