package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"time"
)

func fetchFromSource(ctx context.Context, name string) (string, error) {
	time.Sleep(time.Duration(rand.Intn(500)) * time.Millisecond)
	return fmt.Sprintf("%s 的数据", name), nil
}

func fanOut(ctx context.Context) []string {
	sources := []string{"用户中心", "订单系统", "库存服务"}
	type result struct {
		data string
		err  error
	}
	results := make(chan result, len(sources))
	for _, src := range sources {
		go func(s string) {
			data, err := fetchFromSource(ctx, s)
			results <- result{data: data, err: err}
		}(src)
	}
	var allData []string
	for i := 0; i < len(sources); i++ {
		r := <-results
		if r.err != nil {
			log.Printf("数据源出错: %v", r.err)
			continue
		}
		allData = append(allData, r.data)
	}
	return allData
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	data := fanOut(ctx)
	for _, d := range data {
		fmt.Println(d)
	}
}
