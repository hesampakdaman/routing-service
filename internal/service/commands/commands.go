package commands

import "github.com/hesampakdaman/routing-service/internal/core/models"

type CalculateItinerary struct {
	Source       models.Coord
	Destinations []models.Coord
}
