package main
import (
    "fmt"
)

func modify(s []int) {
    s[0] = 99 // 修改的是底层数组，外部可见
}

s := []int{1, 2, 3}
modify(s)
fmt.Println(s) // [99, 2, 3]

