package auth_test

import (
	"GolangCourse/advancedCourse/simpleHTTPserver/internal/auth"
	"GolangCourse/advancedCourse/simpleHTTPserver/internal/user"
	"testing"
)

// MockUserRepository имитирует репозиторий со свободными именем и email.
type MockUserRepository struct {
}

func (repo *MockUserRepository) Create(u *user.User) (*user.User, error) {
	// return user, nil // Mock implementation, returning the user as is
	return &user.User{
		Email: "a@a.ru",
	}, nil // Mock implementation, returning a user with the provided email
}

func (repo *MockUserRepository) GetByEmail(email string) (*user.User, error) {
	// return &user.User{Email: email}, nil // Mock implementation, returning a user with the provided email
	return nil, nil // Mock implementation, returning nil to simulate no existing user
}

func (repo *MockUserRepository) GetByName(name string) (*user.User, error) {
	// return &user.User{Name: name}, nil // Mock implementation, returning a user with the provided name
	return nil, nil // Mock implementation, returning nil to simulate no existing user
}

// TestAuthRegisterSuccess проверяет, что регистрация возвращает переданный email без ошибки.
func TestAuthRegisterSuccess(t *testing.T) {
	const initialEmail = "a@a.ru"
	authService := auth.NewAuthService(&MockUserRepository{})
	email, err := authService.Register(initialEmail, "123", "SlavaMock")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if email != initialEmail {
		t.Fatalf("Expected email %s, got %s", initialEmail, email)
	}
}
