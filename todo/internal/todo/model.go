package todo

import (
	"net/http"
	"time"
)

// 错误码常量，格式为 {MODULE}_{SEQ}，本模块前缀为 TODO。
const (
	CodeOK                 = "OK"
	CodeTitleEmpty         = "TODO_001"
	CodeTitleTooLong       = "TODO_002"
	CodeDescriptionTooLong = "TODO_003"
	CodeInvalidRequest     = "TODO_004"
	CodeRequestIDTooLong   = "TODO_005"
	CodeIdentityMissing    = "TODO_006"
	CodeMethodNotAllowed   = "TODO_405"
	CodeInternalError      = "TODO_500"
	CodeServiceUnavailable = "TODO_503"
)

// 通用响应提示信息。
const (
	MsgSuccess            = "SUCCESS"
	msgTitleEmpty         = "事项名称不能为空"
	msgTitleTooLong       = "事项名称长度不能超过128"
	msgDescriptionTooLong = "待办描述长度不能超过1024"
	msgInvalidRequest     = "请求格式非法"
	msgRequestIDTooLong   = "请求追踪ID长度不能超过64"
	msgIdentityMissing    = "未获取到有效用户身份"
	msgInternalError      = "系统内部错误"
	msgServiceUnavailable = "服务暂不可用"
	msgMethodNotAllowed   = "请求方法不支持"
)

// 业务常量。
const (
	TitleMaxLength       = 128
	DescriptionMaxLength = 1024
	RequestIDMaxLength   = 64
	StatusPending        = 0
	StatusDone           = 1
	StatusCancelled      = 2
	NotDeleted           = 0
	Deleted              = 1
	MaxBodyBytes         = 64 << 10
	TimeLayout           = "2006-01-02 15:04:05"
	DBWriteTimeout       = time.Second
	HealthCheckTimeout   = time.Second
	ShutdownTimeout      = 10 * time.Second
)

// CreateTodoRequest 新增待办接口入参。
type CreateTodoRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	RequestID   string `json:"requestId"`
}

// TodoItem 待办事项实体，对应 todo_item 表。
type TodoItem struct {
	ID          int64
	TenantID    int64
	Title       string
	Description string
	CreatorID   string
	Status      int8
	IsDeleted   int8
	RequestID   string
	GmtCreate   time.Time
	GmtModified time.Time
}

// CreateTodoResult 新增待办结果。
type CreateTodoResult struct {
	ID          int64
	Title       string
	Description string
	Status      int
	GmtCreate   time.Time
}

// Response 通用出参结构。
type Response struct {
	Code string `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data,omitempty"`
}

// CreateTodoData 新增待办出参业务数据。
type CreateTodoData struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      int    `json:"status"`
	GmtCreate   string `json:"gmtCreate"`
}

// AppError 业务错误，携带错误码、提示信息与 HTTP 状态码。
type AppError struct {
	Code       string
	Msg        string
	HTTPStatus int
}

// Error 实现 error 接口。
func (e *AppError) Error() string {
	return e.Code + ": " + e.Msg
}

// ErrTitleEmpty 事项名称缺失或为空白。
func ErrTitleEmpty() *AppError {
	return &AppError{Code: CodeTitleEmpty, Msg: msgTitleEmpty, HTTPStatus: http.StatusBadRequest}
}

// ErrTitleTooLong 事项名称超过长度上限。
func ErrTitleTooLong() *AppError {
	return &AppError{Code: CodeTitleTooLong, Msg: msgTitleTooLong, HTTPStatus: http.StatusBadRequest}
}

// ErrDescriptionTooLong 待办描述超过长度上限。
func ErrDescriptionTooLong() *AppError {
	return &AppError{Code: CodeDescriptionTooLong, Msg: msgDescriptionTooLong, HTTPStatus: http.StatusBadRequest}
}

// ErrInvalidRequest 请求体格式非法或 Content-Type 不支持。
func ErrInvalidRequest() *AppError {
	return &AppError{Code: CodeInvalidRequest, Msg: msgInvalidRequest, HTTPStatus: http.StatusBadRequest}
}

// ErrRequestIDTooLong 请求追踪 ID 超过长度上限。
func ErrRequestIDTooLong() *AppError {
	return &AppError{Code: CodeRequestIDTooLong, Msg: msgRequestIDTooLong, HTTPStatus: http.StatusBadRequest}
}

// ErrIdentityMissing 未获取到有效用户身份。
func ErrIdentityMissing() *AppError {
	return &AppError{Code: CodeIdentityMissing, Msg: msgIdentityMissing, HTTPStatus: http.StatusUnauthorized}
}

// ErrMethodNotAllowed 请求方法不支持。
func ErrMethodNotAllowed() *AppError {
	return &AppError{Code: CodeMethodNotAllowed, Msg: msgMethodNotAllowed, HTTPStatus: http.StatusMethodNotAllowed}
}

// ErrInternal 系统内部错误。
func ErrInternal() *AppError {
	return &AppError{Code: CodeInternalError, Msg: msgInternalError, HTTPStatus: http.StatusInternalServerError}
}

// ErrServiceUnavailable 功能开关关闭导致服务暂不可用。
func ErrServiceUnavailable() *AppError {
	return &AppError{Code: CodeServiceUnavailable, Msg: msgServiceUnavailable, HTTPStatus: http.StatusServiceUnavailable}
}
