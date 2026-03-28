package main

import "fmt"

func main() {
	ch := make(chan int, 1000)
	for i := 0; i < 1000; i++ {
		go func() {
			ch <- 1
		}()
	}
	count := 0
	for i := 0; i < 1000; i++ {
		count += <-ch
	}
	fmt.Println(count)
}
