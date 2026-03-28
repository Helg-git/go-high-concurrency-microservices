package main
import (
    "io"
    "os"
)

func readFile(path string) ([]byte, error) {
    f, err := os.Open(path)
    if err != nil {
        return nil, err
    }
    defer f.Close() // 经典的 defer 用法

    data, err := io.ReadAll(f)
    if err != nil {
        return nil, err
    }
    return data, nil
}

