package fakes

import (
	"io"
	"net/http"
	"strings"

	"github.com/hesampakdaman/routing-service/internal/adapters/osrm"
)

type FakeOSRMDoer struct{}

func (FakeOSRMDoer) Do(req *http.Request) (*http.Response, error) {
	switch req.URL.Path {
	case RouteAPath:
		return ok(RouteABody), nil
	case RouteBPath:
		return ok(RouteBBody), nil
	default:
		return noRoute(), nil
	}
}

func NewOSRMDefaultClient() *osrm.Client {
	return osrm.NewClient("https://localhost/route/v1/driving", FakeOSRMDoer{})
}

func ok(body string) *http.Response {
	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(body)),
		Header:     http.Header{"Content-Type": []string{"application/json"}},
	}
}

func noRoute() *http.Response {
	return &http.Response{
		StatusCode: http.StatusBadRequest,
		Body:       io.NopCloser(strings.NewReader(NoRouteBody)),
		Header:     http.Header{"Content-Type": []string{"application/json"}},
	}
}
