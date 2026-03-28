package main

import "fmt"

type Node struct {
	name string
	next *Node
}

func main() {
	// a 和 b 都是根对象（栈上的局部变量）
	a := &Node{name: "A", next: nil}
	b := &Node{name: "B", next: a} // b 引用 a
	c := &Node{name: "C", next: nil} // 没被其他对象引用

	// GC 标记过程：
	// 1. 初始标记：从栈扫描到 a、b、c，全部标灰
	// 2. 并发标记：
	//    取出 a -> a 没有引用 -> 标黑
	//    取出 b -> b 引用 a（已黑）-> 标黑
	//    取出 c -> c 没有引用 -> 标黑
	// 注意：c 从栈可达（c 本身就是根对象），所以 c 是活的！
	_ = b
	_ = c
}

// 对比：真正会产生垃圾的情况
func createGarbage() {
	obj := &Node{name: "temp"} // 局部变量
	// 函数返回后，obj 无人引用 -> 下一轮 GC 时就是白色垃圾
	_ = obj
}

func init() {
	_ = fmt.Println // 避免未使用导入
}
