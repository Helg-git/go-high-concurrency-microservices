package main
import (
    "fmt"
    "reflect"
)

// 陷阱：nil 指针赋给 interface，interface 不是 nil
func main() {
    var p *int
    var i interface{} = p
    fmt.Println("i == nil:", i == nil) // false! _type 有值，data 才是 nil
}

// 正确判断：用反射检查值是否为 nil
func isNilInterface(i interface{}) bool {
    if i == nil { return true }
    switch v := reflect.ValueOf(i); v.Kind() {
    case reflect.Ptr, reflect.Map, reflect.Slice,
         reflect.Chan, reflect.Func, reflect.Interface:
        return v.IsNil()
    }
    return false
}

