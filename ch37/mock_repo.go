package user

import "github.com/stretchr/testify/mock"

// mockRepo is a mock implementation using testify/mock for behavior verification.
type mockRepo struct {
	mock.Mock
}

func (m *mockRepo) GetByID(id int) (*User, error) {
	args := m.Called(id)
	if u := args.Get(0); u != nil {
		return u.(*User), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *mockRepo) Create(user *User) error {
	args := m.Called(user)
	return args.Error(0)
}
