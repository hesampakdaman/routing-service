package models

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewItinerarySortsByDurationThenDistance(t *testing.T) {
	// Arrange
	src := mustParseCoord("13.388860,52.517037")
	routeFastShort := Route{
		Source:      src,
		Destination: mustParseCoord("13.397634,52.529407"),
		Duration:    5 * time.Minute,
		Distance:    Meters(1000),
	}
	routeFastLong := Route{
		Source:      src,
		Destination: mustParseCoord("13.428555,52.523219"),
		Duration:    5 * time.Minute, // same duration
		Distance:    Meters(2000),    // longer distance
	}
	routeSlow := Route{
		Source:      src,
		Destination: mustParseCoord("13.5,52.5"),
		Duration:    10 * time.Minute, // longer duration
		Distance:    Meters(500),      // shorter distance
	}
	expected := []Route{
		routeFastShort,
		routeFastLong,
		routeSlow,
	}

	// Act: create new itinerary with unsorted routes
	it, err := NewItinerary([]Route{
		routeSlow,
		routeFastLong,
		routeFastShort,
	})

	// Assert
	assert.Nil(t, err)
	assert.Equal(t, expected, it.Options)
}

func mustParseCoord(s string) Coord {
	coord, err := ParseCoord(s)
	if err != nil {
		panic("could not parse coord: " + s)
	}
	return coord
}
