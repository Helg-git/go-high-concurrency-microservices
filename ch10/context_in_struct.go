package main
import (
    "context"
    "database/sql"
)

// 错误：Context 不应该作为结构体字段长期持有
type UserService struct {
    ctx context.Context // 大忌
}

// 正确：Context 应该通过参数传递
type UserService struct {
    db *sql.DB
}

func (s *UserService) GetUser(ctx context.Context, id string) (*User, error) {
    // ctx 通过参数传入，随请求流转
    return s.db.QueryRowContext(ctx, "SELECT ...").Scan(...)
}

