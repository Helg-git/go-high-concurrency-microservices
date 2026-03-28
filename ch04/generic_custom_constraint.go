package main
import (
    "fmt"
)

import "fmt"

// Namer 约束：只要实现了 Name() string 方法就满足
type Namer interface {
    Name() string
}

type User struct {
    name string
}

func (u User) Name() string { return u.name }

type Product struct {
    title string
}

func (p Product) Name() string { return p.title }

// 打印名称——只要是 Namer 就能传进来
func PrintName[T Namer](item T) {
    fmt.Println(item.Name())
}

func main() {
    PrintName(User{name: "张三"})    // 输出: 张三
    PrintName(Product{title: "iPhone"}) // 输出: iPhone
}

