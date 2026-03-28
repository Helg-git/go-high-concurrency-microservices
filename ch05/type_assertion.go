package main
import (
    "fmt"
)

var x interface{} = 42
n := x.(int)  // 类型断言，把 interface{} 拿回 int
fmt.Println(n + 8) // 输出 50

