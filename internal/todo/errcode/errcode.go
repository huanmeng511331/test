// Package errcode 定义待办模块的错误码与业务异常。
package errcode

import "fmt"

// 错误码常量，对应系分文档 5.1.2 错误码表。
const (
	OK       = "OK"
	TODO_001 = "TODO_001"
	TODO_002 = "TODO_002"
	TODO_003 = "TODO_003"
	TODO_004 = "TODO_004"
	TODO_005 = "TODO_005"
	TODO_006 = "TODO_006"
)

// BizError 业务异常，携带错误码、提示信息与 HTTP 状态码。
type BizError struct {
	Code       string
	Msg        string
	HTTPStatus int
}

// Error 实现 error 接口。
func (e *BizError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Msg)
}

// New 创建业务异常。
func New(code string, msg string, httpStatus int) *BizError {
	return &BizError{Code: code, Msg: msg, HTTPStatus: httpStatus}
}

// ErrUnauthorized 未登录或登录态非法。
func ErrUnauthorized() *BizError {
	return New(TODO_001, "未登录或登录态非法", 401)
}

// ErrInvalidParam 必填参数缺失或参数格式非法。
func ErrInvalidParam(msg string) *BizError {
	return New(TODO_002, msg, 400)
}

// ErrTitleTooLong 事项名称超长。
func ErrTitleTooLong() *BizError {
	return New(TODO_003, "事项名称超长", 400)
}

// ErrDescriptionTooLong 事项描述超长。
func ErrDescriptionTooLong() *BizError {
	return New(TODO_004, "事项描述超长", 400)
}

// ErrInvalidRequestID 幂等请求标识非法。
func ErrInvalidRequestID() *BizError {
	return New(TODO_005, "幂等请求标识非法", 400)
}

// ErrSystemBusy 系统繁忙，存储异常或内部错误。
func ErrSystemBusy() *BizError {
	return New(TODO_006, "系统繁忙，请稍后重试", 500)
}
