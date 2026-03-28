package main
import (
    "fmt"
)

import "fmt"

// 泛型栈：可以存放任意类型的元素
type Stack[T any] struct {
    items []T
}

// 入栈
func (s *Stack[T]) Push(item T) {
    s.items = append(s.items, item)
}

// 出栈，如果栈为空返回零值和 false
func (s *Stack[T]) Pop() (T, bool) {
    if len(s.items) == 0 {
        var zero T
        return zero, false
    }
    item := s.items[len(s.items)-1]
    s.items = s.items[:len(s.items)-1]
    return item, true
}

func main() {
    // int 栈
    s1 := Stack[int]{}
    s1.Push(1)
    s1.Push(2)
    val, _ := s1.Pop()
    fmt.Println(val) // 输出: 2

    // string 栈
    s2 := Stack[string]{}
    s2.Push("hello")
    s2.Push("world")
    val2, _ := s2.Pop()
    fmt.Println(val2) // 输出: world
}

