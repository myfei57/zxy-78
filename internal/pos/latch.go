package pos

import (
	"errors"

	"dredgeship/internal/store"
)

var ErrLatched = errors.New("pos: previous line still latched")

func (s *Service) Latch() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.latch
}

func (s *Service) BeginLine(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.latch {
		return ErrLatched
	}
	if err := s.st.Put(store.KeyPosLatch, true); err != nil {
		return err
	}
	s.latch = true
	s.active = id
	return nil
}
