package service

import (
	"log/slog"

	"github.com/hesampakdaman/routing-service/internal/ports"
)

type Service struct {
	logger *slog.Logger
	osrm   ports.OSRMClient
}

func New(logger *slog.Logger, client ports.OSRMClient) *Service {
	logger = logger.With("component", "service")
	return &Service{logger: logger, osrm: client}
}
