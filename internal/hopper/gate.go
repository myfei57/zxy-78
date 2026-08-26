package hopper

import (
	"dredgeship/internal/event"
	"dredgeship/internal/store"
)

func (s *Service) GateOpen() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.gate
}

func (s *Service) Gate() error {
	s.mu.Lock()
	s.gate = true
	err := s.st.Put(store.KeyHopperGate, true)
	s.mu.Unlock()
	if err != nil {
		return err
	}
	return s.bus.Publish(event.TopicGateOpened, true)
}

func (s *Service) CloseGate() error {
	s.mu.Lock()
	s.gate = false
	err := s.st.Put(store.KeyHopperGate, false)
	s.mu.Unlock()
	if err != nil {
		return err
	}
	return nil
}
