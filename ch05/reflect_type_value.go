package main

import (
    "fmt"
    "reflect"
)

type User struct {
    Name string
    Age  int
}

func main() {
    u := User{Name: "张三", Age: 28}

    // 获取 Type：告诉你"这是什么"
    t := reflect.TypeOf(u)
    fmt.Println("类型名:", t.Name())       // User
    fmt.Println("种类:", t.Kind())          // struct
    fmt.Println("字段数:", t.NumField())    // 2

    // 获取 Value：告诉你"值是什么"
    v := reflect.ValueOf(u)
    fmt.Println("值:", v)                   // {张三 28}
}

