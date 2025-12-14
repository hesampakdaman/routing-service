package osrm

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"golang.org/x/time/rate"

	"github.com/hesampakdaman/routing-service/internal/core/errorx"
	"github.com/hesampakdaman/routing-service/internal/core/models"
)

const BASE_URL = "http://router.project-osrm.org/route/v1/driving"

// backup for testing (seems to be faster as well)
// const BASE_URL = "https://routing.openstreetmap.de/routed-bike/route/v1/driving"

type Client struct {
	baseURL string
	http    HTTPDoer
	limiter *rate.Limiter
}

func NewClient(baseURL string, doer HTTPDoer) *Client {
	return &Client{
		baseURL: baseURL,
		http:    doer,
		limiter: rate.NewLimiter(10, 5),
	}
}

func (c *Client) DrivingV1(ctx context.Context, src, dst models.Coord) (models.Route, error) {
	url := fmt.Sprintf("%s/%s;%s?overview=false", c.baseURL, src.String(), dst.String())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return models.Route{}, err
	}

	if err := c.limiter.Wait(ctx); err != nil {
		return models.Route{}, err
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return models.Route{}, err
	}
	defer func() { _ = resp.Body.Close() }()

	switch resp.StatusCode {
	case http.StatusOK:
		var data drivingRouteResponse
		if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
			return models.Route{}, ErrInvalidOSRMResponse
		}
		if len(data.Routes) == 0 {
			return models.Route{}, errorx.ErrNoRouteFound
		}
		route := data.Routes[0]
		return models.Route{
			Source:      src,
			Destination: dst,
			Duration:    time.Duration(route.Duration * float64(time.Second)),
			Distance:    models.Meters(route.Distance),
		}, nil

	case http.StatusBadRequest:
		var errResp notOKResponse
		if err := json.NewDecoder(resp.Body).Decode(&errResp); err != nil {
			return models.Route{}, ErrInvalidOSRMResponse
		}
		if errResp.Code == codeNoRoute || errResp.Code == codeNoSegment {
			return models.Route{}, errorx.ErrNoRouteFound
		}
		return models.Route{}, fmt.Errorf(
			"%w: osrm error code %s",
			errorx.ErrInternal,
			errResp.Code,
		)

	default:
		return models.Route{}, fmt.Errorf("%w: http %d", ErrUpstream, resp.StatusCode)
	}
}
