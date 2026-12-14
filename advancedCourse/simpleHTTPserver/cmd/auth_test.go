package main

import (
	"GolangCourse/advancedCourse/simpleHTTPserver/internal/auth"
	"GolangCourse/advancedCourse/simpleHTTPserver/internal/user"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// initDB подключает тесты к PostgreSQL по DSN из окружения и файла .env.
func initDB() *gorm.DB {
	err := godotenv.Load(".env")
	if err != nil {
		panic(err)
	}
	db, err := gorm.Open(postgres.Open(os.Getenv("DSN")), &gorm.Config{
		//DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		panic(err)
	}
	return db
}

// initData добавляет тестового пользователя с bcrypt-хешем известного пароля.
func initData(t *testing.T, db *gorm.DB) {
	var fixture = user.User{
		Email:    "test@amail.ru",
		Password: "$2a$10$UYg33rybJuzRGEZOuY5iB.eZoMGIGP4adecdO.KCQFHQbgHFqK8wC",
		Name:     "Test_user",
	}

	err := db.Create(&fixture).Error
	if err != nil {
		panic(err)
	}
	t.Cleanup(func() {
		deleteData(db, fixture)
	})
}

// deleteData физически удаляет фикстуру, чтобы её email можно было использовать снова.
func deleteData(db *gorm.DB, fixture user.User) {
	err := db.Unscoped().Where("email = ?", "test@amail.ru").Delete(&fixture).Error
	if err != nil {
		panic(err)
	}
}

// TestLoginSuccess проверяет, что вход с верными данными возвращает токен.
func TestLoginSuccess(t *testing.T) {
	db := initDB()
	initData(t, db)

	ts := httptest.NewServer(App())
	defer ts.Close()

	data, _ := json.Marshal(&auth.LoginRequest{
		Email:    "test@amail.ru",
		Password: "test",
	})

	res, err := http.Post(ts.URL+"/auth/login", "application/json", bytes.NewReader(data))
	if err != nil {
		t.Fatalf("TEST: Error occurred while making POST request: %v", err)
	}
	if res.StatusCode != http.StatusOK {
		t.Fatalf("TEST: Expected status code %d, got %d", http.StatusOK, res.StatusCode)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("TEST: Error occurred while reading response body: %v", err)
	}
	var resData auth.LoginResponse
	if err := json.Unmarshal(body, &resData); err != nil {
		t.Fatalf("TEST: Error occurred while unmarshalling response body: %v", err)
	}
	if resData.Token == "" {
		t.Fatalf("TEST: Expected non-empty token, got empty string")
	}

	defer res.Body.Close()
}

// TestLoginFailure проверяет отказ во входе для неизвестного email.
func TestLoginFailure(t *testing.T) {
	db := initDB()
	initData(t, db)

	ts := httptest.NewServer(App())
	defer ts.Close()

	data, _ := json.Marshal(&auth.LoginRequest{
		Email:    "a@amail.ru",
		Password: "123_",
	})

	res, err := http.Post(ts.URL+"/auth/login", "application/json", bytes.NewReader(data))
	if err != nil {
		t.Fatalf("TEST: Error occurred while making POST request: %v", err)
	}
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("TEST: Expected status code %d, got %d", http.StatusUnauthorized, res.StatusCode)
	}

	defer res.Body.Close()
}
