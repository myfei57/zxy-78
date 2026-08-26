package jet

import (
	"sync"

	"dredgeship/internal/event"
	"dredgeship/internal/store"
)

type Service struct {
	st   *store.Store
	bus  *event.Bus
	mu   sync.Mutex
	open bool
}

func New(st *store.Store, bus *event.Bus) *Service {
	return &Service{st: st, bus: bus}
}

func (s *Service) Open() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.open
}

func (s *Service) View() View {
	s.mu.Lock()
	defer s.mu.Unlock()
	return View{Open: s.open}
}
