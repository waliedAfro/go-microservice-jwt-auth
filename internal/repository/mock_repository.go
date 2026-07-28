package repository

type MockRepository struct {
	users map[string]string
}

func NewMockRepository() *MockRepository {
	return &MockRepository{
		users: map[string]string{
			"walied": "password123",
			"faris":  "secret456",
		},
	}
}

func (r *MockRepository) Validate(username, password string) bool {
	p, ok := r.users[username]
	return ok && p == password
}
