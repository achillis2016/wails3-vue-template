package model

// R 统一返回结构，前端 API 封装层可据此解析。
// 由于 Wails 通过 bindings 直接调用，此结构仅为参考范式。
type R[T any] struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data T      `json:"data"`
}

// Ok 快捷成功响应
func Ok[T any](data T) R[T] {
	return R[T]{Code: 0, Msg: "ok", Data: data}
}

// Fail 快捷失败响应
func Fail[T any](code int, msg string) R[T] {
	return R[T]{Code: code, Msg: msg}
}
