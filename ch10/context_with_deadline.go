package main
import (
    "context"
    "time"
)

// 方式一：指定超时时长（推荐，更直观）
ctx, cancel := context.WithTimeout(parentCtx, 3*time.Second)
defer cancel()

// 方式二：指定绝对截止时间
deadline := time.Now().Add(3 * time.Second)
ctx, cancel := context.WithDeadline(parentCtx, deadline)
defer cancel()

