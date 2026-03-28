package main
import (
    "errors"
    "fmt"
    "os"
)

func readConfig(path string) (*Config, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        // 用 %w 包装原始错误，保留错误链
        return nil, fmt.Errorf("读取配置文件 %s 失败: %w", path, err)
    }
    // ... 解析配置
    return &Config{}, nil
}

func main() {
    _, err := readConfig("config.json")
    if err != nil {
        // errors.Is 沿着错误链查找
        if errors.Is(err, os.ErrNotExist) {
            fmt.Println("配置文件不存在")
        }
        // errors.Unwrap 获取原始错误
        unwrapped := errors.Unwrap(err)
        fmt.Println("原始错误:", unwrapped)
    }
}

