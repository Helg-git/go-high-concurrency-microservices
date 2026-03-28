package main

import (
	"fmt"
	"sync"
)

// 错误写法
func main() {
	var wg sync.WaitGroup
	wg.Add(1)
	wg.Done()
	wg.Done() // 计数器变成 -1，后续 Wait 会 panic
}
