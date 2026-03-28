package main
import (
    "context"
    "net/http"
)

// 定义 key 类型（自定义类型避免冲突）
type traceIDKey struct{}

// 中间件：从 Header 中提取 TraceID，注入 Context
func TraceMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        traceID := r.Header.Get("X-Trace-ID")
        if traceID == "" {
            traceID = generateTraceID() // 生成新的
        }
        // 把 TraceID 放进 Context
        ctx := context.WithValue(r.Context(), traceIDKey{}, traceID)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}

// 业务代码：从 Context 中取出 TraceID
func handleOrder(ctx context.Context, orderID string) error {
    // 取值时要做类型断言
    traceID, _ := ctx.Value(traceIDKey{}).(string)
    log.Printf("[%s] 处理订单 %s", traceID, orderID)
    // ...
    return nil
}

