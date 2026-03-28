package main
import (
    "context"
)

// 好的做法：自定义类型作为 key
type userIDKey struct{}
ctx := context.WithValue(parentCtx, userIDKey{}, "user_42")

// 不好的做法：用字符串做 key（容易冲突）
ctx := context.WithValue(parentCtx, "userID", "user_42")

