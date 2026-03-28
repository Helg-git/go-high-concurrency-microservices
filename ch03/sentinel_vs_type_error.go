package main
import (
    "errors"
    "fmt"
)

// 风格一：sentinel error（哨兵错误），适合简单、可枚举的错误
var ErrNotFound = errors.New("用户不存在")

func findUser(id int) (*User, error) {
    return nil, ErrNotFound
}

// 调用方用 errors.Is 判断
if errors.Is(err, ErrNotFound) { /* 处理"找不到" */ }

// 风格二：自定义 error type，适合需要携带额外信息的错误
type ValidationError struct {
    Field   string
    Message string
}
func (e *ValidationError) Error() string {
    return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

