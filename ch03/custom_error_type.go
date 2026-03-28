package main
import (
    "errors"
    "fmt"
)

// 自定义错误类型，携带 HTTP 状态码
type HTTPError struct {
    StatusCode int
    Message    string
}

func (e *HTTPError) Error() string {
    return fmt.Sprintf("HTTP %d: %s", e.StatusCode, e.Message)
}

func fetchUser(id int) (*User, error) {
    if id <= 0 {
        return nil, &HTTPError{StatusCode: 400, Message: "用户 ID 无效"}
    }
    // ... 查数据库
    return &User{}, nil
}

func main() {
    _, err := fetchUser(-1)
    if err != nil {
        var httpErr *HTTPError
        // errors.As 沿着错误链找到匹配的类型
        if errors.As(err, &httpErr) {
            fmt.Printf("状态码: %d
", httpErr.StatusCode) // 400
        }
    }
}

