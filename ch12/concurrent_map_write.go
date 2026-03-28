package main

import (
	"fmt"
	"time"
)

func main() {
	m := make(map[string]int)
	for i := 0; i < 100; i++ {
		go func(id int) {
			m[fmt.Sprintf("key-%d", id)] = id
		}(i)
	}
	time.Sleep(time.Second)
}
