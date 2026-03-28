package main
import (
    "fmt"
)

import "fmt"

// 返回一个迭代器函数，生成从 start 到 start+n-1 的序列
func Count(start, n int) func(yield func(int) bool) {
    return func(yield func(int) bool) {
        for i := start; i < start+n; i++ {
            // yield 返回 false 表示调用方要停止遍历
            if !yield(i) {
                return
            }
        }
    }
}

func main() {
    // 用 for range 遍历自定义迭代器
    for v := range Count(10, 5) {
        fmt.Println(v) // 输出: 10, 11, 12, 13, 14
    }
}

