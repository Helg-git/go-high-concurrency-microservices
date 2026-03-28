package main
import (
    "fmt"
    "reflect"
)

type Calculator struct{}

func (c Calculator) Add(a, b int) int { return a + b }

func callMethod(obj interface{}, methodName string, args ...interface{}) []reflect.Value {
    v := reflect.ValueOf(obj)
    method := v.MethodByName(methodName)
    if !method.IsValid() {
        fmt.Printf("方法 %s 不存在
", methodName)
        return nil
    }

    // 把参数转成 []reflect.Value
    in := make([]reflect.Value, len(args))
    for i, arg := range args {
        in[i] = reflect.ValueOf(arg)
    }

    return method.Call(in)
}

func main() {
    calc := Calculator{}
    results := callMethod(calc, "Add", 3, 5)
    fmt.Println(results[0].Int()) // 输出 8
}

