package todo

import "fmt"

// 错误码定义，格式 {MODULE}_{SEQ}。
const (
	CodeOK         = "OK"
	CodeTodo001    = "TODO_001"
	CodeTodo002    = "TODO_002"
	CodeTodo003    = "TODO_003"
	CodeTodo004    = "TODO_004"
	CodeSupport001 = "SUPPORT_001"
)

// 常量定义。
const (
	MaxItemNameLen = 100
	MaxItemDescLen = 1000
	StatusTodo     = 0
	DeleteFlagNo   = 0
	MsgSuccess     = "SUCCESS"
)

// BizError 带业务错误码的自定义异常。
type BizError struct {
	Code  string
	Msg   string
	Cause error
}

func (e *BizError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Msg)
}

// NewBizError 构造业务异常。
func NewBizError(code, msg string) *BizError {
	return &BizError{Code: code, Msg: msg}
}

// NewBizErrorWithCause 构造携带底层原因的异常，用于日志记录根因，对外文案保持不变。
func NewBizErrorWithCause(code, msg string, cause error) *BizError {
	return &BizError{Code: code, Msg: msg, Cause: cause}
}
