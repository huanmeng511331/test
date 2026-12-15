// Package model 定义待办模块的领域模型与传输对象。
package model

import "time"

// 状态与逻辑删除常量，对应系分文档 5.1.1.2。
const (
	StatusTodo     int8 = 0
	StatusDone     int8 = 1
	StatusCanceled int8 = 2

	NotDeleted int8 = 0
	Deleted    int8 = 1
)

// TodoItem 待办事项数据对象，映射 todo_item 表。
type TodoItem struct {
	ID          int64
	TenantID    int64
	RequestID   string
	Title       string
	Description string
	Status      int8
	CreateBy    string
	IsDeleted   int8
	GmtCreate   time.Time
	GmtModified time.Time
}

// CreateTodoRequest 创建待办请求。身份字段由入口从登录态注入，不参与 JSON 反序列化。
type CreateTodoRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	RequestID   string `json:"requestId"`
	TenantID    int64  `json:"-"`
	UserID      string `json:"-"`
}

// CreateTodoResponse 创建待办返回数据。
type CreateTodoResponse struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      int8   `json:"status"`
	RequestID   string `json:"requestId"`
	GmtCreate   string `json:"gmtCreate"`
}

// APIResponse 通用出参结构 {code, msg, data}。
type APIResponse struct {
	Code string      `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data"`
}
