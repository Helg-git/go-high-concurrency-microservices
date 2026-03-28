package main

import "fmt"

func main() {
	var count int
	for i := 0; i < 1000; i++ {
		go func() {
			count++
		}()
	}
	fmt.Println(count)
}
