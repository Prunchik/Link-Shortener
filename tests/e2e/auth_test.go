package e2e

import (
	"bytes"
	"context"
	"demo1/internal/app"
	"demo1/internal/auth"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

type authTest struct {
	name               string
	url                string
	body               *bytes.Reader
	status             int
	tokenShouldBeEmpty bool
}

func TestRegistrationAndLoginSuccess(t *testing.T) {
	ctx := context.Background()
	container, config := startPostgresContainer(ctx)
	defer container.Terminate(ctx)
	app := app.NewApp(config)
	testServer := startTestServer(app)
	defer testServer.Close()
	autoMigrate(app.DB)
	tests := append(correctData(), inCorrectData()...)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := http.Post(testServer.URL+tt.url, "application/json", tt.body)
			if err != nil {
				t.Fatal(err)
			}
			defer res.Body.Close()

			resData, err := io.ReadAll(res.Body)
			if err != nil {
				t.Fatal(err)
			}
			if res.StatusCode != tt.status {
				t.Fatalf("expected status %d got %d, body %d:", tt.status, res.StatusCode, res.Body)
			}
			var resp auth.RegisterResponse
			if !tt.tokenShouldBeEmpty {
				if err = json.Unmarshal(resData, &resp); err != nil {
					t.Fatalf("failed to unmarshal success response: %v, body: %s", err, resData)
				}
				if resp.Token == "" {
					t.Fatal("expected non-empty token in successful response")
				}
			}

			if err != nil {
				t.Fatalf("failed to unmarshal response: %v, body: %s", err, resData)
			}
			if tt.tokenShouldBeEmpty && resp.Token != "" {
				t.Fatal("expected empty token")
			}
			if !tt.tokenShouldBeEmpty && resp.Token == "" {
				t.Fatal("expected non-empty token")
			}
		})
	}
}

func correctData() []authTest {
	registerData, _ := json.Marshal(&auth.RegisterRequest{
		Email:    "a@a.ru",
		Password: "1",
		Name:     "A",
	})
	loginData, _ := json.Marshal(&auth.LoginRequest{
		Email:    "a@a.ru",
		Password: "1",
	})
	return []authTest{
		{
			name:               "valid register",
			url:                "/auth/register",
			body:               bytes.NewReader(registerData),
			status:             http.StatusOK,
			tokenShouldBeEmpty: false,
		}, {
			name:               "valid login",
			url:                "/auth/login",
			body:               bytes.NewReader(loginData),
			status:             http.StatusOK,
			tokenShouldBeEmpty: false,
		},
	}
}
func inCorrectData() []authTest {
	registerData, _ := json.Marshal(&auth.RegisterRequest{
		Email:    "a@a",
		Password: "2",
		Name:     "A",
	})
	loginData, _ := json.Marshal(&auth.LoginRequest{
		Email:    "a@a.ru",
		Password: "",
	})
	return []authTest{
		{
			name:               "invalid register",
			url:                "/auth/register",
			body:               bytes.NewReader(registerData),
			status:             http.StatusBadRequest,
			tokenShouldBeEmpty: true,
		}, {
			name:               "invalid login",
			url:                "/auth/login",
			body:               bytes.NewReader(loginData),
			status:             http.StatusBadRequest,
			tokenShouldBeEmpty: true,
		},
	}
}
