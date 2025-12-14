package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/hesampakdaman/routing-service/internal/adapters/osrm"
	"github.com/hesampakdaman/routing-service/internal/core/errorx"
)

func mapErrToStatusCode(err error) int {
	switch {
	case errors.Is(err, errorx.ErrNoRouteFound):
		return http.StatusNotFound

	case errors.Is(err, context.DeadlineExceeded):
		return http.StatusGatewayTimeout

	case errors.Is(err, osrm.ErrUpstream):
		return http.StatusBadGateway

	default:
		return http.StatusInternalServerError
	}
}

func errorMessage(err error) string {
	switch {
	case errors.Is(err, errorx.ErrNoRouteFound):
		return "no routes found"

	case errors.Is(err, context.DeadlineExceeded):
		return "request timed out"

	case errors.Is(err, osrm.ErrUpstream):
		return "osrm upstream failure"

	default:
		return "itinerary calculation error"
	}
}
