package ports

import (
	"context"

	"github.com/hesampakdaman/routing-service/internal/core/models"
)

type OSRMClient interface {
	DrivingV1(ctx context.Context, src models.Coord, dst models.Coord) (models.Route, error)
}
