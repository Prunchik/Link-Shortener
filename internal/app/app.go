package app

import (
	"demo1/configs"
	"demo1/internal/auth"
	"demo1/internal/link"
	"demo1/internal/stat"
	"demo1/internal/user"
	"demo1/pkg/db"
	"demo1/pkg/event"
	"net/http"
)

type App struct {
	DB      *db.Db
	Handler *http.ServeMux
}

func NewApp(config *configs.Config) *App {
	dataBase := db.NewDb(config)
	router := http.NewServeMux()
	eventBus := event.NewEventBus()

	linkRepository := link.NewLinkRepository(dataBase)
	userService := user.NewUserRepository(dataBase)
	statRepository := stat.NewStatRepository(dataBase)

	authService := auth.NewAuthService(userService)
	statService := stat.NewStatService(&stat.StatServiceDeps{EventBus: eventBus, StatRepository: statRepository})

	auth.NewAuthHandler(router, auth.AuthHandlerDeps{
		AuthService: authService,
		Config:      config})

	link.NewLinkHandler(router, link.LinkHandlerDeps{
		Repository: linkRepository,
		Config:     config,
		EventBus:   eventBus,
	})
	stat.NewStatHandler(router, stat.StatHandlerDeps{
		Repository: statRepository,
		Config:     config})

	go statService.AddClick()
	return &App{
		DB:      dataBase,
		Handler: router,
	}
}
