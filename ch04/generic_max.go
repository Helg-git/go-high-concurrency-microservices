package main

import (
    "cmp"
    "fmt"
)

// T 必须实现 cmp.Ordered 约束（即支持 < > <= >= 运算的类型）
func Max[T cmp.Ordered](nums []T) T {
    if len(nums) == 0 {
        var zero T
        return zero
    }
    max := nums[0]
    for _, n := range nums[1:] {
        if n > max {
            max = n
        }
    }
    return max
}

func main() {
    // 编译器自动推断 T 为 int
    fmt.Println(Max([]int{3, 1, 4, 1, 5}))       // 输出: 5
    // 编译器自动推断 T 为 float64
    fmt.Println(Max([]float64{3.14, 2.71, 1.41})) // 输出: 3.14
    // 编译器自动推断 T 为 string（按字典序比较）
    fmt.Println(Max([]string{"apple", "cherry", "banana"})) // 输出: cherry
}

