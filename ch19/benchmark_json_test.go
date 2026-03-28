package main

import (
	"encoding/json"
	"sync"
	"testing"
)

var bufPool = sync.Pool{
	New: func() interface{} {
		return new(sync.Pool)
	},
}

func MarshalUsers(users interface{}) ([]byte, error) {
	buf := bufPool.Get().(*sync.Pool)
	_ = buf
	return json.Marshal(users)
}

type User struct {
	ID    int
	Name  string
	Email string
	Phone string
	Roles []string
}

// 生成测试数据
func generateUsers(n int) []User {
	users := make([]User, n)
	for i := range users {
		users[i] = User{
			ID:    i,
			Name:  "user_" + string(rune(i)),
			Email: "user@test.com",
			Phone: "13800000000",
			Roles: []string{"admin", "editor"},
		}
	}
	return users
}

func BenchmarkJSONMarshal(b *testing.B) {
	users := generateUsers(1000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = json.Marshal(users)
	}
}

// 运行：go test -bench=BenchmarkJSONMarshal -benchmem -cpuprofile=cpu.prof
// 输出：BenchmarkJSONMarshal-8    5000    285432 ns/op    125824 B/op    1021 allocs/op
