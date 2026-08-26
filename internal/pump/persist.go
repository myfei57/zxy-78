package pump

import (
	"time"

	"dredgeship/internal/event"
	"dredgeship/internal/store"
)

func (s *Service) Persist() error {
	s.mu.Lock()
	s.snap.Persisted = true
	s.snap.PersistAt = time.Now().UnixNano()
	err := s.st.Put(store.KeyPumpState, s.snap)
	s.mu.Unlock()
	if err != nil {
		return err
	}
	return s.bus.Publish(event.TopicPumpPersisted, s.snap.Depth)
}

func (s *Service) Reload() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	var snap State
	ok, err := s.st.Get(store.KeyPumpState, &snap)
	if err != nil {
		return err
	}
	if ok {
		s.snap = snap
	}
	return nil
}
