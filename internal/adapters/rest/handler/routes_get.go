package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/hesampakdaman/routing-service/internal/core/models"
	"github.com/hesampakdaman/routing-service/internal/service/commands"
)

type GetRoutesResponse struct {
	Source string     `json:"source"`
	Routes []RouteDTO `json:"routes"`
}

type RouteDTO struct {
	Destination string  `json:"destination"`
	Duration    float64 `json:"duration"`
	Distance    float64 `json:"distance"`
}

func (h Handler) GetRoutes(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	source, err := models.ParseCoord(q.Get("src"))
	if err != nil || len(q["src"]) != 1 {
		http.Error(w, "invalid argument: src", http.StatusBadRequest)
		return
	}

	if len(q["dst"]) == 0 {
		http.Error(w, "invalid argument: dst", http.StatusBadRequest)
		return
	}

	destinations := make([]models.Coord, len(q["dst"]))
	for i, dst := range q["dst"] {
		coord, err := models.ParseCoord(dst)
		if err != nil {
			http.Error(w, "invalid argument: dst", http.StatusBadRequest)
			return
		}
		destinations[i] = coord
	}

	it, err := h.svc.Itinerary(
		r.Context(),
		commands.CalculateItinerary{Source: source, Destinations: destinations},
	)
	if err != nil {
		switch {
		case errors.Is(err, context.Canceled):
			return

		default:
			http.Error(w, errorMessage(err), mapErrToStatusCode(err))
			return
		}
	}

	resp := toResponseStruct(it)
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(&resp); err != nil {
		http.Error(w, "output error", http.StatusInternalServerError)
		return
	}
}

func toResponseStruct(it models.Itinerary) GetRoutesResponse {
	routes := make([]RouteDTO, len(it.Options))
	for i, route := range it.Options {
		routes[i] = RouteDTO{
			Destination: route.Destination.String(),
			Duration:    route.Duration.Seconds(),
			Distance:    route.Distance.Float64(),
		}
	}

	return GetRoutesResponse{
		Source: it.Source.String(),
		Routes: routes,
	}
}
