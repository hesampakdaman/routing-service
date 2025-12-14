package bootstrap

import (
	"log/slog"
	"net/http"

	"github.com/hesampakdaman/routing-service/internal/adapters/rest"
	"github.com/hesampakdaman/routing-service/internal/ports"
	"github.com/hesampakdaman/routing-service/internal/service"
)

type App struct {
	Service *service.Service
	Router  http.Handler
}

func NewApp(logger *slog.Logger, client ports.OSRMClient) App {
	svc := service.New(logger, client)
	router := rest.NewRouter(logger, svc)
	return App{Service: svc, Router: router}
}
