package drag

import (
	"sync"

	"dredgeship/internal/event"
	"dredgeship/internal/store"
)

type Service struct {
	st          *store.Store
	bus         *event.Bus
	mu          sync.Mutex
	lowered     bool
	depth       int
	active      string
	offsetCache float64
	offsetSet   bool
	threshold   float64
}

func New(st *store.Store, bus *event.Bus) *Service {
	s := &Service{st: st, bus: bus, threshold: 100}
	s.WireBaselineRefresh()
	return s
}

func (s *Service) Depth() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.depth
}

func (s *Service) Lowered() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lowered
}

func (s *Service) ActiveLine() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.active
}
