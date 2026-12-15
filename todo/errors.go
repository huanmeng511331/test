package todo

import (
	"errors"
	"fmt"
)

// 错误码常量，对应系分 5.1.1.2 错误码表。
const (
	CodeOK              = "OK"
	CodeNameEmpty       = "TODO_001"
	CodeNameTooLong     = "TODO_002"
	CodeDescTooLong     = "TODO_003"
	CodeInvalidReqID    = "TODO_004"
	CodeNoLoginUser     = "TODO_005"
	CodeWriteFailed     = "TODO_006"
	CodeFeatureDisabled = "TODO_007"
	CodeInvalidParam    = "TODO_008"
)

// BizError 带错误码的业务异常。
type BizError struct {
	Code    string
	Message string
	Cause   error
}

// Error 实现 error 接口。
func (e *BizError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Unwrap 支持 errors.Is/As 穿透到原始异常。
func (e *BizError) Unwrap() error {
	return e.Cause
}

// NewBizError 创建业务异常，cause 可为 nil。
func NewBizError(code, message string, cause error) *BizError {
	return &BizError{Code: code, Message: message, Cause: cause}
}

// AsBizError 提取业务异常，非业务异常返回 false。
func AsBizError(err error) (*BizError, bool) {
	var bizErr *BizError
	if errors.As(err, &bizErr) {
		return bizErr, true
	}
	return nil, false
}

// ErrDuplicateKey 持久层唯一索引冲突信号，用于幂等并发兜底。
var ErrDuplicateKey = errors.New("duplicate key")
