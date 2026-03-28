package main

import (
	"bytes"
	"encoding/json"
	"sync"
)

var bufPool = sync.Pool{
	New: func() interface{} {
		return new(bytes.Buffer)
	},
}

// 从池子中获取 Buffer，用完归还
func MarshalWithPool(v interface{}) ([]byte, error) {
	buf := bufPool.Get().(*bytes.Buffer)
	buf.Reset() // 关键：重置状态！

	defer func() {
		buf.Reset() // 归还前再次清空
		bufPool.Put(buf)
	}()

	err := json.NewEncoder(buf).Encode(v)
	if err != nil {
		return nil, err
	}
	// 复制一份返回，因为 buf 的所有权要还给 Pool
	result := make([]byte, buf.Len())
	copy(result, buf.Bytes())
	return result, nil
}

func main() {
	data := map[string]string{"hello": "world"}
	result, err := MarshalWithPool(data)
	if err != nil {
		panic(err)
	}
	println(string(result))
}
