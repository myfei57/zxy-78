package pump

import (
	"errors"

	"dredgeship/internal/event"
	"dredgeship/internal/store"
)

type OverflowGate interface {
	Closed() bool
}

var ErrOverflowOpen = errors.New("pump: overflow gate not closed")

func (s *Service) Stop(ov OverflowGate) error {
	if !ov.Closed() {
		return ErrOverflowOpen
	}
	s.mu.Lock()
	s.snap.Running = false
	err := s.st.Put(store.KeyPumpRunning, false)
	s.mu.Unlock()
	if err != nil {
		return err
	}
	return s.bus.Publish(event.TopicPumpStopped, false)
}

func (s *Service) EmergencyStop(ov OverflowGate) error {
	if !ov.Closed() {
		return ErrOverflowOpen
	}
	s.mu.Lock()
	s.snap.Running = false
	s.mu.Unlock()
	return s.bus.Publish(event.TopicPumpStopped, false)
}
