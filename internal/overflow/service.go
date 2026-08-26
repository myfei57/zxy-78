package overflow

import (
	"sync"

	"dredgeship/internal/event"
	"dredgeship/internal/store"
)

type Service struct {
	st     *store.Store
	bus    *event.Bus
	mu     sync.Mutex
	closed bool
	cached *float64
}

func New(st *store.Store, bus *event.Bus) *Service {
	s := &Service{st: st, bus: bus}
	s.WireMapRefresh()
	return s
}

func (s *Service) Closed() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.closed
}

func (s *Service) View() View {
	s.mu.Lock()
	defer s.mu.Unlock()
	return View{Closed: s.closed, Cached: s.cached != nil}
}
