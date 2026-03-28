package main
import (
    "fmt"
    "reflect"
)

func describeStruct(i interface{}) {
    t := reflect.TypeOf(i)
    v := reflect.ValueOf(i)

    // 确保传入的是结构体
    if t.Kind() != reflect.Struct {
        fmt.Println("不是结构体")
        return
    }

    for i := 0; i < t.NumField(); i++ {
        field := t.Field(i)           // 字段信息（类型、tag 等）
        value := v.Field(i)           // 字段值
        fmt.Printf("字段: %-10s 类型: %-8s 值: %v
",
            field.Name, field.Type, value)
    }
}

