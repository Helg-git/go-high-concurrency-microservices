package main
import (
    "context"
)

ctx := context.WithValue(parentCtx, "traceID", "abc-123")
ctx := context.WithValue(parentCtx, userIDKey{}, "user_42")

