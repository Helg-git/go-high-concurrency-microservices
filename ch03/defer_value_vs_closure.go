package main
import (
    "fmt"
)

// 值传递：参数在 defer 声明时就求值了（"拍照"）
func main() {
    i := 0
    defer fmt.Println("defer 里的 i =", i) // 相当于 defer fmt.Println(0)
    i = 100
    fmt.Println("函数体的 i =", i)
}
// 输出：函数体的 i = 100 → defer 里的 i = 0

// 闭包：捕获变量本身，执行时读取最新值（"直播"）
func main() {
    i := 0
    defer func() { fmt.Println("闭包里的 i =", i) }()
    i = 100
    fmt.Println("函数体的 i =", i)
}
// 输出：函数体的 i = 100 → 闭包里的 i = 100

