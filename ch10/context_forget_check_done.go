package main
import (
    "context"
)

// 错误：拿着 Context 却从不检查
func process(ctx context.Context, data []int) []int {
    results := make([]int, 0, len(data))
    for _, d := range data {
        results = append(results, heavyCompute(d))
        // 没有检查 ctx.Done()！即使取消了也在傻算
    }
    return results
}

// 正确：定期检查取消信号
func process(ctx context.Context, data []int) ([]int, error) {
    results := make([]int, 0, len(data))
    for _, d := range data {
        select {
        case <-ctx.Done():
            return nil, ctx.Err() // 提前退出
        default:
            results = append(results, heavyCompute(d))
        }
    }
    return results, nil
}

