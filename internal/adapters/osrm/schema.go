package osrm

type drivingRouteResponse struct {
	Code   string `json:"code"`
	Routes []struct {
		Duration float64 `json:"duration"`
		Distance float64 `json:"distance"`
		Legs     []struct {
			Duration float64 `json:"duration"`
			Distance float64 `json:"distance"`
		} `json:"legs"`
	} `json:"routes"`
}

type notOKResponse struct {
	Code string `json:"code"`
}

const (
	codeNoRoute   = "NoRoute"
	codeNoSegment = "NoSegment"
)
