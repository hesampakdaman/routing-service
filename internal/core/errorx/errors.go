package errorx

import "errors"

var (
	ErrInternal       = errors.New("internal server error")
	ErrNoRouteFound   = errors.New("no route found")
	ErrSourceConflict = errors.New("itinerary must contain single source")
)
