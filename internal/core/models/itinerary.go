package models

import (
	"cmp"
	"slices"

	"github.com/hesampakdaman/routing-service/internal/core/errorx"
)

type Itinerary struct {
	Source  Coord
	Options []Route
}

func NewItinerary(rs []Route) (Itinerary, error) {
	if len(rs) == 0 {
		return Itinerary{}, errorx.ErrNoRouteFound
	}

	src := rs[0].Source
	for _, r := range rs {
		if src != r.Source {
			return Itinerary{}, errorx.ErrSourceConflict
		}
	}

	it := Itinerary{Source: src, Options: rs}
	it.Sort()

	return it, nil
}

func (it *Itinerary) Sort() {
	slices.SortFunc(it.Options, func(a, b Route) int {
		if d := cmp.Compare(a.Duration, b.Duration); d != 0 {
			return d
		}
		return cmp.Compare(a.Distance, b.Distance)
	})
}
