package main

import (
    "encoding/json/v2"
    "fmt"
)

type Config struct {
    Host     string `json:",omitzero"`  // 零值时输出字段但值为 null
    Port     int    `json:",omitempty"` // 零值时省略字段
    Debug    bool   `json:",omitempty"` // false 时省略
    MaxConn  int    `json:",omitzero"`  // 0 时输出 "maxConn": 0
}

func main() {
    cfg := Config{Host: "", Port: 0, Debug: false, MaxConn: 0}
    data, _ := json.Marshal(cfg)
    fmt.Println(string(data))
    // v2 输出: {"host":null,"maxConn":0}
    // 对比 v1 输出: {}（所有零值字段全部被省略）
}

