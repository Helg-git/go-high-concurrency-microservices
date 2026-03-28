package main

import "fmt"

// 预分配 slice 和 map 的容量

// 差的做法：没有预分配，频繁扩容
func badBuild(ids []string) map[string]bool {
	m := make(map[string]bool) // 容量为 0
	for _, id := range ids {
		m[id] = true // 每次 map 扩容都可能堆分配
	}
	return m
}

// 好的做法：预分配容量
func goodBuild(ids []string) map[string]bool {
	m := make(map[string]bool, len(ids)) // 一次分配够
	for _, id := range ids {
		m[id] = true
	}
	return m
}

func main() {
	ids := []string{"a", "b", "c", "d", "e"}
	_ = badBuild(ids)
	_ = goodBuild(ids)
	fmt.Println("done")
}
