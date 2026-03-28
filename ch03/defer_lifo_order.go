package main
import (
    "fmt"
)

func main() {
    defer fmt.Println("第 1 个 defer")
    defer fmt.Println("第 2 个 defer")
    defer fmt.Println("第 3 个 defer")
    fmt.Println("函数体")
}

