package osrm

import "errors"

var (
	ErrInvalidOSRMResponse = errors.New("invalid response from OSRM")
	ErrUpstream            = errors.New("OSRM upstream error")
)
