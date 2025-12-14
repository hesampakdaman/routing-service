package fakes

const (
	// Fake OSRM request paths
	RouteAPath = "/route/v1/driving/13.388860,52.517037;13.397634,52.529407"
	RouteBPath = "/route/v1/driving/13.388860,52.517037;13.428555,52.523219"

	// Success responses
	RouteABody = `{
		"code":"Ok",
		"routes":[{"duration":465.2,"distance":1879.4}]
	}`

	RouteBBody = `{
		"code":"Ok",
		"routes":[{"duration":712.6,"distance":4123.0}]
	}`

	// Failure response
	NoRouteBody = `{"code":"NoRoute"}`
)
