package valve

import (
	"sync"

	"dredgeship/internal/event"
	"dredgeship/internal/store"
)

type Service struct {
	st    *store.Store
	bus   *event.Bus
	mu    sync.Mutex
	sea   bool
	alarm bool
}

func New(st *store.Store, bus *event.Bus) *Service {
	return &Service{st: st, bus: bus}
}

func (s *Service) SeaOpen() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.sea
}

func (s *Service) AlarmActive() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.alarm
}

func (s *Service) View() View {
	s.mu.Lock()
	defer s.mu.Unlock()
	return View{SeaOpen: s.sea, Alarm: s.alarm}
}
