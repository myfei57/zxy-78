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
	// Persist the latch before marking the line as started. If the save fails we
	// must not flip the in-memory latch: otherwise the console sees a 200 and the
	// survey line looks started, while the latch is wedged true and every later
	// line fails with ErrLatched. Surface the failure instead.
	if err := s.st.Put(store.KeyPosLatch, true); err != nil {
		return err
	}
	s.latch = true
	s.active = id
	return nil
}
