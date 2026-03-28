package main
import (
    "context"
    "fmt"
    "time"
)

func main() {
    // 创建一个可取消的根 Context
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel() // 确保最终会释放资源

    // 启动多个 Goroutine，都监听同一个 Context
    for i := 0; i < 3; i++ {
        go worker(ctx, i)
    }

    // 模拟：2 秒后主 Goroutine 决定取消
    time.Sleep(2 * time.Second)
    cancel() // 一声令下，所有 worker 收到信号
    time.Sleep(1 * time.Second) // 等 worker 退出
}

func worker(ctx context.Context, id int) {
    for {
        select {
        case <-ctx.Done():
            fmt.Printf("worker %d: 收到取消信号，退出
", id)
            return
        default:
            fmt.Printf("worker %d: 工作中...
", id)
            time.Sleep(500 * time.Millisecond)
        }
    }
}

