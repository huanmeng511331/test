package todo

import "fmt"

// 业务错误码，见系分 5.1.2 错误码表。
const (
	CodeEmptyTitle         = "TODO_001"
	CodeTitleTooLong       = "TODO_002"
	CodeDescriptionTooLong = "TODO_003"
	CodeInvalidTenant      = "TODO_004"
	CodeSystemError        = "TODO_500"
)

// BizError 业务异常，携带错误码与用户可读提示。
type BizError struct {
	Code string
	Msg  string
}

// Error 实现 error 接口。
func (e *BizError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Msg)
}

func newBizError(code string, msg string) *BizError {
	return &BizError{Code: code, Msg: msg}
}
