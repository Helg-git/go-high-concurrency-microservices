package main
import (
    "fmt"
)

// 验证扩容行为：cap 并不是每次只涨 1
s := make([]int, 0)
for i := 0; i < 10; i++ {
    s = append(s, i)
    fmt.Printf("len=%d, cap=%d
", len(s), cap(s))
}
// len=1,cap=1 → len=2,cap=2 → len=3,cap=4 → len=5,cap=8 → len=9,cap=16

