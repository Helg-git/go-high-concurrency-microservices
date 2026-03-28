package main
import (
    "context"
    "fmt"
    "io"
    "net/http"
    "time"
)

func fetchUserData(ctx context.Context, userID string) ([]byte, error) {
    // 给这次请求设 3 秒超时
    reqCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
    defer cancel()

    req, _ := http.NewRequestWithContext(reqCtx, "GET",
        "https://api.example.com/users/"+userID, nil)

    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        // 超时会返回 context.DeadlineExceeded 错误
        return nil, fmt.Errorf("请求失败: %w", err)
    }
    defer resp.Body.Close()

    return io.ReadAll(resp.Body)
}

