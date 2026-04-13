package e2e

import (
	"context"
	"demo1/configs"
	"demo1/internal/app"
	"demo1/internal/link"
	"demo1/internal/stat"
	"demo1/internal/user"
	"demo1/pkg/db"
	"fmt"
	"net/http/httptest"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

func startPostgresContainer(ctx context.Context) (testcontainers.Container, *configs.Config) {
	req := testcontainers.ContainerRequest{
		Image:        "postgres:latest",
		ExposedPorts: []string{"5432/tcp"},
		Env: map[string]string{
			"POSTGRES_USER":     "test",
			"POSTGRES_PASSWORD": "test",
			"POSTGRES_DB":       "testdb",
		},
		WaitingFor: wait.ForListeningPort("5432/tcp").WithStartupTimeout(20 * time.Second),
	}
	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		panic(err)
	}
	host, _ := container.Host(ctx)
	port, _ := container.MappedPort(ctx, "5432")

	dsn := fmt.Sprintf(
		"host=%s port=%s user=test password=test dbname=testdb sslmode=disable",
		host,
		port.Port())

	config := configs.Config{
		Db: configs.DbConfig{Dsn: dsn}}

	return container, &config
}

func autoMigrate(db *db.Db) {
	err := db.AutoMigrate(&user.User{}, &link.Link{}, &stat.Stat{})
	if err != nil {
		panic(err)
	}
}
func startTestServer(app *app.App) *httptest.Server {
	return httptest.NewServer(app.Handler)
}
