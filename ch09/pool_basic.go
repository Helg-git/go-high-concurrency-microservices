package main
import (
    "fmt"
    "sync"
)

var once sync.Once

once.Do(func() {
    panic("something went wrong") // 这里 panic 了
})

// 后续再次调用 once.Do，行为取决于 Go 版本
once.Do(func() {
    fmt.Println("Go 1.21 之前这行永远不会执行（panic 后 done 仍被置 1），Go 1.21+ 修复了这个问题，panic 后会重试")
})

