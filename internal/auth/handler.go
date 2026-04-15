package auth

import (
	"demo1/configs"
	"demo1/pkg/jwt"
	"demo1/pkg/req"
	"demo1/pkg/res"
	"net/http"
)

type AuthHandlerDeps struct {
	*AuthService
	*configs.Config
}

type AuthHandler struct {
	*AuthService
	*configs.Config
}

func NewAuthHandler(router *http.ServeMux, deps AuthHandlerDeps) {
	handler := &AuthHandler{deps.AuthService, deps.Config}
	router.HandleFunc("POST /auth/login", handler.Login())
	router.HandleFunc("POST /auth/register", handler.Register())
}

func (auth *AuthHandler) Login() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := req.HandleBody[LoginRequest](&w, r)
		if err != nil {
			return
		}

		_, err = auth.SearchLogin(body.Email, body.Password)
		if err != nil {
			res.Json(w, err.Error(), http.StatusUnauthorized)
			return
		}

		token, err := jwt.NewJWT(auth.Config.Auth.Secret).Create(jwt.JWTData{Email: body.Email})
		if err != nil {
			res.Json(w, err.Error(), http.StatusInternalServerError)
			return
		}

		data := LoginResponse{
			Token: token,
		}
		res.Json(w, data, http.StatusOK)
	}
}

func (auth *AuthHandler) Register() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := req.HandleBody[RegisterRequest](&w, r)
		if err != nil {
			return
		}

		_, err = auth.Registration(body.Email, body.Password, body.Name)
		if err != nil {
			res.Json(w, err.Error(), http.StatusInternalServerError)
			return
		}

		token, err := jwt.NewJWT(auth.Config.Auth.Secret).Create(jwt.JWTData{Email: body.Email})
		if err != nil {
			res.Json(w, err.Error(), http.StatusInternalServerError)
			return
		}

		data := RegisterResponse{Token: token}
		res.Json(w, data, http.StatusCreated)
	}
}
