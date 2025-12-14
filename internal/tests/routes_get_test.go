package tests

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/hesampakdaman/routing-service/internal/adapters/rest/handler"
)

const (
	// These values must align with fake OSRM responses
	Source = "13.388860,52.517037"

	DstACoords   = "13.397634,52.529407"
	DstADuration = 465.2
	DstADistance = 1879.4

	DstBCoords   = "13.428555,52.523219"
	DstBDuration = 712.6
	DstBDistance = 4123.0

	// For this coord the fake osrm client must NoRoute
	DstNoRoute = "0.0,0.0"
)

func TestGetItineraryHappyPath(t *testing.T) {
	// Arrange
	t.Parallel()
	fx := NewFixture(t)
	expected := []handler.RouteDTO{
		routeDTO(DstACoords, DstADuration, DstADistance),
	}

	// Act
	var payload handler.GetRoutesResponse
	resp, err := fx.DoJSON(
		http.MethodGet,
		fmt.Sprintf("/routes?src=%s&dst=%s", Source, DstACoords),
		nil,
		&payload,
	)
	require.NoError(t, err)

	// Assert
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, Source, payload.Source)
	assert.Equal(t, expected, payload.Routes)
}

func TestGetItineraryAShouldComeBeforeB(t *testing.T) {
	// Arrange
	t.Parallel()
	fx := NewFixture(t)
	expected := []handler.RouteDTO{
		routeDTO(DstACoords, DstADuration, DstADistance),
		routeDTO(DstBCoords, DstBDuration, DstBDistance),
	}

	// Act: Call with B coords first
	var payload handler.GetRoutesResponse
	resp, err := fx.DoJSON(
		http.MethodGet,
		fmt.Sprintf(
			"/routes?src=%s&dst=%s&dst=%s",
			Source,
			DstBCoords,
			DstACoords,
		),
		nil,
		&payload,
	)
	require.NoError(t, err)

	// Assert: A should come first
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, Source, payload.Source)
	assert.Equal(t, expected, payload.Routes)
}

func TestGetItineraryPartialResults(t *testing.T) {
	// Arrange
	t.Parallel()
	fx := NewFixture(t)
	expected := []handler.RouteDTO{
		routeDTO(DstACoords, DstADuration, DstADistance),
	}

	// Act: second destination returns 400
	var payload handler.GetRoutesResponse
	resp, err := fx.DoJSON(
		http.MethodGet,
		fmt.Sprintf("/routes?src=%s&dst=%s&dst=%s", Source, DstACoords, DstNoRoute),
		nil,
		&payload,
	)
	require.NoError(t, err)

	// Assert: service returns partial result with no error
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, Source, payload.Source)
	assert.Equal(t, expected, payload.Routes)
}

func TestGetItineraryNoRouteShouldReturn404(t *testing.T) {
	// Arrange
	t.Parallel()
	fx := NewFixture(t)

	// Act
	var payload handler.GetRoutesResponse
	resp, err := fx.DoJSON(
		http.MethodGet,
		fmt.Sprintf("/routes?src=%s&dst=%s", Source, DstNoRoute),
		nil,
		&payload,
	)

	// Assert
	assert.Error(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func TestGetItineraryInvalidSrcShouldReturn400(t *testing.T) {
	// Arrange
	t.Parallel()
	fx := NewFixture(t)

	// Act
	var payload handler.GetRoutesResponse
	resp, err := fx.DoJSON(
		http.MethodGet,
		fmt.Sprintf("/routes?src=not-a-coord&dst=%s", DstACoords),
		nil,
		&payload,
	)

	// Assert
	assert.Error(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestGetItineraryOneInvalidDstShouldReturn400(t *testing.T) {
	// Arrange
	t.Parallel()
	fx := NewFixture(t)

	// Act: one valid dst, one invalid dst
	var payload handler.GetRoutesResponse
	resp, err := fx.DoJSON(
		http.MethodGet,
		fmt.Sprintf(
			"/routes?src=%s&dst=%s&dst=not-a-coord",
			Source,
			DstACoords,
		),
		nil,
		&payload,
	)

	// Assert
	assert.Error(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func routeDTO(dst string, dur, dist float64) handler.RouteDTO {
	return handler.RouteDTO{
		Destination: dst,
		Duration:    dur,
		Distance:    dist,
	}
}
