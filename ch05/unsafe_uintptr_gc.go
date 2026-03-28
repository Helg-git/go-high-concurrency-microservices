package main
import (
    "fmt"
    "reflect"
)

type Secret struct {
    name string // 小写，私有字段
}

func main() {
    s := Secret{name: "hidden"}
    v := reflect.ValueOf(&s).Elem()
    f := v.Field(0)
    fmt.Println(f.CanSet()) // false！私有字段不可修改

    // 强行修改会 panic
    // f.SetString("oops") // panic: reflect.Value.SetString using value obtained using unexported field
}

