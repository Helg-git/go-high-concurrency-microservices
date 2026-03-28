package main
import (
    "fmt"
    "reflect"
)

u := User{Name: "张三"}

// 传值：拿到的是副本，修改无效
v := reflect.ValueOf(u)
v.FieldByName("Name").SetString("李四") // panic!

// 传指针：才能修改原始值
v = reflect.ValueOf(&u).Elem()
v.FieldByName("Name").SetString("李四") // OK
fmt.Println(u.Name) // 李四

