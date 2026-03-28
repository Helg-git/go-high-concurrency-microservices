package main
import (
    "context"
    "database/sql"
    "fmt"
    "time"
)

func queryUser(ctx context.Context, db *sql.DB, userID string) (*User, error) {
    // 查询超时 5 秒
    qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
    defer cancel()

    row := db.QueryRowContext(qCtx,
        "SELECT id, name, email FROM users WHERE id = ?", userID)

    var user User
    if err := row.Scan(&user.ID, &user.Name, &user.Email); err != nil {
        return nil, fmt.Errorf("查询失败: %w", err)
    }
    return &user, nil
}

