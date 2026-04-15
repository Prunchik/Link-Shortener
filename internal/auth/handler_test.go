package auth_test

import (
	"bytes"
	"demo1/configs"
	"demo1/internal/auth"
	"demo1/internal/user"
	"demo1/pkg/db"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func bootstrap() (*auth.AuthHandler, sqlmock.Sqlmock, error) {
	database, mock, err := sqlmock.New()
	if err != nil {
		return nil, nil, err
	}
	gormDB, err := gorm.Open(postgres.New(postgres.Config{Conn: database}))
	if err != nil {
		return nil, nil, err
	}
	userRepo := user.NewUserRepository(&db.Db{
		DB: gormDB,
	})
	handler := auth.AuthHandler{
		AuthService: auth.NewAuthService(userRepo),
		Config: &configs.Config{
			Auth: configs.AuthConfig{Secret: "secret"},
		},
	}
	return &handler, mock, nil
}
func TestLoginSuccess(t *testing.T) {
	handler, mock, err := bootstrap()
	if err != nil {
		t.Fatal(err)
	}
	rows := sqlmock.NewRows([]string{
		"email", "password"}).AddRow(
		"a@a.ru",
		"$2a$10$GkB0S9D/eNf9znMF0F7k6eqMuLfQ6tmZjDBGPeCwE.wwRkYhFMqDq")
	mock.ExpectQuery("SELECT").WillReturnRows(rows)
	data, err := json.Marshal(&auth.LoginRequest{
		Email:    "a@a.ru",
		Password: "1",
	})
	if err != nil {
		t.Fatal(err)
	}
	reader := bytes.NewReader(data)
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/auth/login", reader)

	handler.Login()(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d", http.StatusOK, w.Code)
	}
}

func TestRegisterSuccess(t *testing.T) {
	handler, mock, err := bootstrap()
	if err != nil {
		t.Fatal(err)
	}
	selectRows := sqlmock.NewRows([]string{
		"email", "password",
	})
	insertRows := sqlmock.NewRows([]string{"id"}).AddRow(1)

	mock.ExpectQuery("SELECT").WillReturnRows(selectRows)
	mock.ExpectBegin()
	mock.ExpectQuery("INSERT").WillReturnRows(insertRows)
	mock.ExpectCommit()
	data, err := json.Marshal(&auth.RegisterRequest{
		Email:    "a@a.ru",
		Password: "1",
		Name:     "Олег",
	})
	if err != nil {
		t.Fatal(err)
	}
	reader := bytes.NewReader(data)
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/auth/register", reader)
	handler.Register()(w, r)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected %d, got %d", http.StatusCreated, w.Code)
	}
}
