package dens

import (
	"sync"

	"dredgeship/internal/event"
	"dredgeship/internal/store"
)

type Service struct {
	st       *store.Store
	bus      *event.Bus
	mu       sync.Mutex
	baseline float64
	offset   float64
	revision int
}

func New(st *store.Store, bus *event.Bus) *Service {
	s := &Service{st: st, bus: bus, baseline: 1000, offset: 1000, revision: 1}
	var base Baseline
	if ok, err := st.Get(store.KeyDensBaseline, &base); err == nil && ok {
		s.baseline = base.Baseline
		s.offset = base.Offset
		s.revision = base.Revision
	}
	return s
}

func (s *Service) Offset() float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.offset
}

func (s *Service) Baseline() float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.baseline
}

func (s *Service) Revision() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.revision
}

func (s *Service) View() View {
	s.mu.Lock()
	defer s.mu.Unlock()
	return View{Baseline: s.baseline, Offset: s.offset, Revision: s.revision}
}
