package hopper

import (
	"sync"

	"dredgeship/internal/event"
	"dredgeship/internal/store"
)

type Service struct {
	st     *store.Store
	bus    *event.Bus
	mu     sync.Mutex
	gate   bool
	maps   map[string]float64
	cache  map[float64]float64
	factor float64
}

func New(st *store.Store, bus *event.Bus) *Service {
	s := &Service{
		st:     st,
		bus:    bus,
		maps:   DefaultCompartments(),
		cache:  map[float64]float64{},
		factor: 1.5,
	}
	s.WireCurveRefresh()
	return s
}

func DefaultCompartments() map[string]float64 {
	return map[string]float64{
		"bow":   40,
		"mid":   60,
		"stern": 50,
	}
}
