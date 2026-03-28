package main

import (
	"fmt"
	"sync"
)

// 错误写法
func doWork(wg sync.WaitGroup) { // 值传递，复制了 WaitGroup
	defer wg.Done()
}
