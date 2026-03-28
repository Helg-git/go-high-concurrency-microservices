package main
import (
    "fmt"
)

var counter int
for i := 0; i < 1000; i++ {
    go func() {
        counter++
    }()
}
fmt.Println(counter) // 你以为会输出 1000？

