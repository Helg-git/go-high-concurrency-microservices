package user

import "errors"

// User represents a user entity.
type User struct {
	ID    int
	Name  string
	Email string
}

// UserRepository defines the user data access interface.
type UserRepository interface {
	GetByID(id int) (*User, error)
	Create(user *User) error
}

// UserService contains business logic that depends on the repository interface.
type UserService struct {
	repo UserRepository
}

// NewUserService creates a new UserService with dependency injection.
func NewUserService(repo UserRepository) *UserService {
	return &UserService{repo: repo}
}

// GetUserName returns the name of a user by ID.
func (s *UserService) GetUserName(id int) (string, error) {
	u, err := s.repo.GetByID(id)
	if err != nil {
		return "", err
	}
	return u.Name, nil
}

// stubRepo is a hard-coded fake implementation for testing.
type stubRepo struct {
	users map[int]*User
}

func (r *stubRepo) GetByID(id int) (*User, error) {
	u, ok := r.users[id]
	if !ok {
		return nil, errors.New("user not found")
	}
	return u, nil
}

func (r *stubRepo) Create(user *User) error {
	r.users[user.ID] = user
	return nil
}
