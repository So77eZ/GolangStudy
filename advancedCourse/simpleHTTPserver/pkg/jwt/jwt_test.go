package jwt_test

import (
	"GolangCourse/advancedCourse/simpleHTTPserver/pkg/jwt"
	"testing"
)

// TestJWTCreate проверяет, что после выпуска и разбора токена сохраняется email.
func TestJWTCreate(t *testing.T) {
	const email = "a@a.ru"
	jwtService := jwt.NewJWT("jwt-test-only-secret")
	token, err := jwtService.Create(jwt.JWTData{
		Email: email,
	})
	if err != nil {
		t.Fatalf("TEST: Error: %v", err)
	}
	if token == "" {
		t.Fatalf("TEST: Empty token")
	}
	isValid, data := jwtService.Parse(token)
	if !isValid {
		t.Fatalf("TEST: Invalid token")
	}
	if data.Email != email {
		t.Fatalf("TEST: Unexpected email in token, got: %v, expected: %v", data.Email, email)
	}
}
