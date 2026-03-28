package main
import (
    "context"
)

func fetchDataFast(ctx context.Context) (string, error) {
    ctx, cancel := context.WithCancel(ctx)
    defer cancel()

    result := make(chan string, 3) // 缓冲 3 个，防止 Goroutine 阻塞

    // 并发请求三个数据源
    go func() {
        data, _ := fetchFromRedis(ctx)
        result <- data // 第一个返回的会被 select 选中
    }()
    go func() {
        data, _ := fetchFromDB(ctx)
        result <- data
    }()
    go func() {
        data, _ := fetchFromCache(ctx)
        result <- data
    }()

    select {
    case res := <-result:
        cancel() // 拿到结果，通知其他 Goroutine 别再查了
        return res, nil
    case <-ctx.Done():
        return "", ctx.Err()
    }
}

