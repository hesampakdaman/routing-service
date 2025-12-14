package rest

import (
	"log/slog"
	"net/http"

	"github.com/hesampakdaman/routing-service/internal/adapters/rest/handler"
	"github.com/hesampakdaman/routing-service/internal/service"
)

func NewRouter(logger *slog.Logger, svc *service.Service) *http.ServeMux {
	handler := handler.New(logger, svc)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /routes", handler.GetRoutes)

	return mux
}
