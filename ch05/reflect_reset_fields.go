package main
import (
    "fmt"
    "reflect"
)

func resetFields(i interface{}) {
    v := reflect.ValueOf(i)
    // 必须是指针，才能修改原始值
    if v.Kind() != reflect.Ptr || v.Elem().Kind() != reflect.Struct {
        fmt.Println("需要传入结构体指针")
        return
    }
    v = v.Elem() // 解引用，拿到结构体本身

    for i := 0; i < v.NumField(); i++ {
        // CanSet 检查字段是否可写
        if v.Field(i).CanSet() {
            v.Field(i).SetZero() // 将字段设为零值
        }
    }
}

