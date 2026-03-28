package user_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetUserHandler(t *testing.T) {
	// Prepare test data
	repo := &stubRepo{
		users: map[int]*User{
			1: {ID: 1, Name: "张三", Email: "zhangsan@test.com"},
		},
	}
	// handler := NewUserHandler(NewUserService(repo))

	// Create test request
	req := httptest.NewRequest("GET", "/users/1", nil)
	w := httptest.NewRecorder() // Use Recorder to capture response

	// Call handler
	_ = req
	_ = w
	// handler.GetUser(w, req)

	// Verify response
	if w.Code != http.StatusOK {
		t.Errorf("got status %d, want %d", w.Code, http.StatusOK)
	}

	// Verify response body (JSON)
	var resp User
	json.NewDecoder(w.Body).Decode(&resp)
	if resp.Name != "张三" {
		t.Errorf("got name %q, want %q", resp.Name, "张三")
	}
}
