package auth_test

import (
	"demo1/internal/auth"
	"demo1/internal/user"
	"testing"
)

type mockUserRepository struct {
}

func (repo *mockUserRepository) Create(*user.User) (*user.User, error) {
	return &user.User{Email: "a@a.ru"}, nil
}
func (repo *mockUserRepository) FindByEmail(string) (*user.User, error) {
	return nil, nil
}

func TestRegistrationSuccess(t *testing.T) {
	const emailConst = "a@a.ru"
	authService := auth.NewAuthService(&mockUserRepository{})
	email, err := authService.Registration(emailConst, "1", "Олег")
	if err != nil {
		t.Fatal(err)
	}
	if email != emailConst {
		t.Fatalf("expected %s, got %s", emailConst, email)
	}

}
