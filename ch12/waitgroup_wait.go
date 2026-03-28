package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		fmt.Println("Goroutine 开始工作")
		time.Sleep(2 * time.Second)
		fmt.Println("Goroutine 完成工作")
	}()
	wg.Wait()
	fmt.Println("main 退出")
}
