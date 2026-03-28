package main

import (
    "encoding/json/v2"
    "fmt"
    "strings"
)

type LogEntry struct {
    Level   string `json:"level"`
    Message string `json:"message"`
}

func main() {
    // 模拟 JSON Lines 格式的日志
    input := `{"level":"info","message":"server started"}
{"level":"error","message":"connection failed"}
{"level":"info","message":"retrying..."}`

    // v2 直接反序列化 JSON Lines
    var entries []LogEntry
    json.Unmarshal([]byte(input), &entries)
    // entries 自动解析为 3 条记录

    for _, e := range entries {
        fmt.Printf("[%s] %s
", e.Level, e.Message)
    }
}

