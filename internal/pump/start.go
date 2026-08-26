package pump

import (
	"errors"

	"dredgeship/internal/event"
	"dredgeship/internal/store"
)

type JetGate interface {
	Open() bool
}

var ErrJetNotOpen = errors.New("pump: jet water not open")

func (s *Service) Start(jt JetGate) error {
	if !jt.Open() {
		return ErrJetNotOpen
	}
	s.mu.Lock()
	s.snap.Running = true
	err := s.st.Put(store.KeyPumpRunning, true)
	s.mu.Unlock()
	if err != nil {
		return err
	}
	return s.bus.Publish(event.TopicPumpStarted, true)
}

func (s *Service) Resume(jt JetGate) error {
	if !jt.Open() {
		return ErrJetNotOpen
	}
	s.mu.Lock()
	s.snap.Running = true
	s.mu.Unlock()
	return s.bus.Publish(event.TopicPumpStarted, true)
}
