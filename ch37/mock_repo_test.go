package user

import "testing"

func TestGetUserNameWithMock(t *testing.T) {
	mockRepo := new(mockRepo)

	// Register expectation: GetByID(1) returns 张三
	mockRepo.On("GetByID", 1).Return(&User{
		ID: 1, Name: "张三", Email: "zhangsan@test.com",
	}, nil)

	svc := NewUserService(mockRepo)
	name, err := svc.GetUserName(1)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if name != "张三" {
		t.Errorf("got %q, want %q", name, "张三")
	}

	// Verify GetByID was actually called once with argument 1
	mockRepo.AssertExpectations(t)
}
