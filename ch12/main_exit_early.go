package main

import (
	"fmt"
	"time"
)

func main() {
	go func() {
		fmt.Println("Goroutine 开始工作")
		time.Sleep(2 * time.Second)
		fmt.Println("Goroutine 完成工作")
	}()
	fmt.Println("main 退出")
}
