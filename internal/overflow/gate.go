package overflow

import (
	"dredgeship/internal/event"
	"dredgeship/internal/store"
)

func (s *Service) Close() error {
	s.mu.Lock()
	s.closed = true
	err := s.st.Put(store.KeyOverflowGate, true)
	s.mu.Unlock()
	if err != nil {
		return err
	}
	return s.bus.Publish(event.TopicOverflowClosed, true)
}

func (s *Service) OpenGate() error {
	s.mu.Lock()
	s.closed = false
	err := s.st.Put(store.KeyOverflowGate, false)
	s.mu.Unlock()
	if err != nil {
		return err
	}
	return nil
}
