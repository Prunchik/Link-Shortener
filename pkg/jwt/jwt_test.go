package jwt_test

import (
	"demo1/pkg/jwt"
	"testing"
)

func TestJWT(t *testing.T) {
	const email = "a@a.ru"
	jwtService := jwt.NewJWT("47DEQpj8HBSa+/TImW+5JCeuQeRkm5NMpJWZG3hSuFU=")

	token, err := jwtService.Create(jwt.JWTData{Email: email})
	if err != nil {
		t.Fatal(err)
	}
	isValid, data := jwtService.Parse(token)
	if isValid != true {
		t.Fatalf("token parsing failed")
	}
	if data.Email != email {
		t.Errorf("expected email %s, got %s", email, data.Email)
	}
}
