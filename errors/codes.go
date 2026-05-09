package errors

import "fmt"

// 通用错误码
const (
	CodeOK         = 0
	CodeInternal   = 1000
	CodeDBError    = 1001
	CodeNotFound   = 1002
	CodeValidation = 1003
)

// AppError 统一业务错误
type AppError struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

func (e *AppError) Error() string {
	return fmt.Sprintf("[%d] %s", e.Code, e.Msg)
}

func New(code int, msg string) *AppError {
	return &AppError{Code: code, Msg: msg}
}

func Newf(code int, format string, args ...any) *AppError {
	return &AppError{Code: code, Msg: fmt.Sprintf(format, args...)}
}

func IsNotFound(err error) bool {
	if e, ok := err.(*AppError); ok {
		return e.Code == CodeNotFound
	}
	return false
}
