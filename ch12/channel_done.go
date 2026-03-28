package main

import (
	"fmt"
	"time"
)

func main() {
	done := make(chan struct{})
	go func() {
		fmt.Println("Goroutine 开始工作")
		time.Sleep(2 * time.Second)
		fmt.Println("Goroutine 完成工作")
		close(done)
	}()
	<-done
	fmt.Println("main 退出")
}
