package user

import "testing"

func TestGetUserName(t *testing.T) {
	// Prepare test data
	repo := &stubRepo{
		users: map[int]*User{
			1: {ID: 1, Name: "张三", Email: "zhangsan@test.com"},
		},
	}
	svc := NewUserService(repo)

	// Test: user found
	name, err := svc.GetUserName(1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if name != "张三" {
		t.Errorf("got %q, want %q", name, "张三")
	}

	// Test: user not found
	_, err = svc.GetUserName(999)
	if err == nil {
		t.Error("expected error, got nil")
	}
}
