package main

import (
	"demo1/configs"
	"demo1/internal/app"
	"demo1/pkg/middleware"
	"fmt"
	"net/http"
)

func main() {
	config := configs.LoadConfig()
	myApp := app.NewApp(config)

	// Middleware
	stack := middleware.Chain(
		middleware.CORS,
		middleware.Logging,
	)
	// server
	server := http.Server{
		Addr:    ":8080",
		Handler: stack(myApp.Handler),
	}

	fmt.Println("server is listening on port :8080")

	err := server.ListenAndServe()
	if err != nil {
		panic(err)
	}

}
