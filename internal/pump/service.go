package pump

import (
	"sync"

	"dredgeship/internal/event"
	"dredgeship/internal/store"
)

type State struct {
	Depth     int
	Running   bool
	Persisted bool
	PersistAt int64
	Curve     Curve
}

type Service struct {
	st   *store.Store
	bus  *event.Bus
	mu   sync.Mutex
	snap State
}

func New(st *store.Store, bus *event.Bus) *Service {
	return &Service{
		st:  st,
		bus: bus,
		snap: State{
			Depth: 6,
			Curve: Curve{Slope: 1, Base: 0, Revision: 1},
		},
	}
}

func (s *Service) Depth() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.snap.Depth
}

func (s *Service) SetDepth(depth int) {
	s.mu.Lock()
	s.snap.Depth = depth
	s.mu.Unlock()
}

func (s *Service) Running() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.snap.Running
}

func (s *Service) Persisted() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.snap.Persisted
}

func (s *Service) View() View {
	s.mu.Lock()
	defer s.mu.Unlock()
	return View{
		Running:   s.snap.Running,
		Depth:     s.snap.Depth,
		Persisted: s.snap.Persisted,
		PersistAt: s.snap.PersistAt,
		Revision:  s.snap.Curve.Revision,
		Slope:     s.snap.Curve.Slope,
		Base:      s.snap.Curve.Base,
	}
}
