package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

var pool = sync.Pool{
	New: func() interface{} {
		return "fresh object"
	},
}

func main() {
	pool.Put("object A")
	pool.Put("object B")

	// 此时池子里有两个对象
	obj := pool.Get()
	fmt.Println("GC 前 Get:", obj) // "object A" 或 "object B"

	// 手动触发 GC
	runtime.GC()
	time.Sleep(100 * time.Millisecond)

	// GC 后池子已清空，会调 New
	obj2 := pool.Get()
	fmt.Println("GC 后 Get:", obj2) // "fresh object"
}
