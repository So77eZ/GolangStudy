package auth_test

import (
	"GolangCourse/advancedCourse/simpleHTTPserver/configs"
	"GolangCourse/advancedCourse/simpleHTTPserver/internal/auth"
	"GolangCourse/advancedCourse/simpleHTTPserver/internal/user"
	"GolangCourse/advancedCourse/simpleHTTPserver/pkg/db"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// bootstrapTestDB подключает реальный репозиторий GORM к драйверу sqlmock.
func bootstrapTestDB() (*auth.AuthHandler, sqlmock.Sqlmock, error) {
	database, mock, err := sqlmock.New()
	if err != nil {
		return nil, nil, err
	}

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: database}))

	if err != nil {
		return nil, nil, err
	}

	userRepository := user.NewUserRepository(&db.Db{DB: gormDB})

	handler := auth.AuthHandler{
		Config: &configs.Config{
			Auth: configs.AuthConfig{
				Secret: "testsecret",
			},
		},
		AuthService: auth.NewAuthService(userRepository),
	}
	return &handler, mock, nil
}

// TestAuthLoginHandlerSuccess проверяет, что вход с верным паролем возвращает 200.
func TestAuthLoginHandlerSuccess(t *testing.T) {
	mockHandler, mock, err := bootstrapTestDB()

	if err != nil {
		t.Fatalf("Failed to bootstrap test DB: %v", err)
		return
	}

	rows := sqlmock.NewRows([]string{"email", "password"}).
		AddRow("test@amail.ru", "$2a$10$UYg33rybJuzRGEZOuY5iB.eZoMGIGP4adecdO.KCQFHQbgHFqK8wC")
	mock.ExpectQuery("SELECT").WillReturnRows(rows)

	data, _ := json.Marshal(&auth.LoginRequest{
		Email:    "test@amail.ru",
		Password: "test",
	})

	reader := bytes.NewReader(data)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/auth/login", reader)
	req.Header.Set("Content-Type", "application/json")

	mockHandler.Login()(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("There were unfulfilled expectations: %v", err)
	}

}

// TestAuthRegisterHandlerSuccess проверяет создание пользователя и ответ 201.
func TestAuthRegisterHandlerSuccess(t *testing.T) {
	mockHandler, mock, err := bootstrapTestDB()

	if err != nil {
		t.Fatalf("Failed to bootstrap test DB: %v", err)
		return
	}

	// Поиск по имени и затем по email возвращает пустые результаты.
	rows := sqlmock.NewRows([]string{"email", "password", "name"})
	mock.ExpectQuery("SELECT").WillReturnRows(rows)
	mock.ExpectQuery("SELECT").WillReturnRows(rows)

	// INSERT с RETURNING отдаёт GORM ID созданной записи.
	mock.ExpectBegin()
	mock.ExpectQuery("INSERT").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	mock.ExpectCommit()

	data, _ := json.Marshal(&auth.RegisterRequest{
		Email:    "test@amail.ru",
		Password: "test",
		Name:     "Test User",
	})

	reader := bytes.NewReader(data)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/auth/register", reader)
	req.Header.Set("Content-Type", "application/json")

	mockHandler.Register()(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("Expected status code %d, got %d", http.StatusCreated, w.Code)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("There were unfulfilled expectations: %v", mock.ExpectationsWereMet())
	}

}
