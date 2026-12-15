package model

import "fmt"

// 结果码常量。
const (
	ResultOK       = "OK"
	ResultTodo001  = "TODO_001"
	ResultTodo002  = "TODO_002"
	ResultTodo003  = "TODO_003"
	ResultTodo004  = "TODO_004"
	ResultTodo005  = "TODO_005"
)

// AppError 携带结果码与提示信息的业务异常。
type AppError struct {
	Code string
	Msg  string
	Err  error
}

// Error 实现 error 接口。
func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Msg, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Msg)
}

// Unwrap 支持 errors.Is/As 链式判断。
func (e *AppError) Unwrap() error {
	return e.Err
}

// NewAppError 构造业务异常。
func NewAppError(code, msg string, err error) *AppError {
	return &AppError{Code: code, Msg: msg, Err: err}
}
