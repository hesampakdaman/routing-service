package models

import (
	"time"
)

type Route struct {
	Source      Coord
	Destination Coord
	Duration    time.Duration
	Distance    Meters
}
