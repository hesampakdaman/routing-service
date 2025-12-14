package models

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

type Coord struct {
	Lon float64
	Lat float64
}

func (c Coord) String() string {
	return fmt.Sprintf("%.6f,%.6f", c.Lon, c.Lat)
}

func ParseCoord(s string) (Coord, error) {
	parts := strings.Split(s, ",")
	if len(parts) != 2 {
		return Coord{}, fmt.Errorf("parse error: coordinates")
	}

	lon, err := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
	if err != nil {
		return Coord{}, fmt.Errorf("parse error: longitude float conversion")
	}

	lat, err := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	if err != nil {
		return Coord{}, fmt.Errorf("parse error: latitude float conversion")
	}

	if math.Abs(lon) > 180 || math.Abs(lat) > 90 {
		return Coord{}, fmt.Errorf("parse error: coordinate out of range")
	}

	return Coord{Lon: lon, Lat: lat}, nil
}
