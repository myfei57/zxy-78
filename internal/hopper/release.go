package hopper

import (
	"dredgeship/internal/event"
	"dredgeship/internal/store"
)

func (s *Service) LockDischarge() error {
	s.mu.Lock()
	err := s.st.Put(store.KeyHopperRelease, false)
	s.mu.Unlock()
	if err != nil {
		return err
	}
	return s.bus.Publish(event.TopicDischargeLock, true)
}

func (s *Service) ReleaseLatch() error {
	s.mu.Lock()
	err := s.st.Put(store.KeyHopperRelease, true)
	s.mu.Unlock()
	if err != nil {
		return err
	}
	return s.bus.Publish(event.TopicDischargeFree, true)
}

func (s *Service) CanDischarge() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	var released bool
	ok, err := s.st.Get(store.KeyHopperRelease, &released)
	if err != nil || !ok {
		return true
	}
	return released
}
