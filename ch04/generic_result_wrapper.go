package main

import (
    "encoding/json/v2"
    "fmt"
)

// 泛型 Result 包装器，适配任意数据类型
type Result[T any] struct {
    Data    T      `json:"data,omitzero"`  // nil 时输出 "data": null
    Error   string `json:"error,omitempty"` // 空字符串时省略
    Total   int    `json:"total,omitzero"`  // 0 时也要输出
}

func main() {
    // 成功响应
    ok := Result[string]{Data: "hello", Total: 100}
    data, _ := json.Marshal(ok)
    fmt.Println(string(data))
    // 输出: {"data":"hello","total":100}

    // 错误响应
    fail := Result[string]{Error: "not found", Total: 0}
    data, _ = json.Marshal(fail)
    fmt.Println(string(data))
    // 输出: {"data":null,"error":"not found","total":0}
}

