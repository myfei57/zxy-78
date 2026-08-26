package valve

import (
	"errors"

	"dredgeship/internal/event"
	"dredgeship/internal/store"
)

type HopperGate interface {
	GateOpen() bool
}

var ErrGateClosed = errors.New("valve: hopper gate not open")

func (s *Service) OpenSea(hp HopperGate) error {
	if !hp.GateOpen() {
		return ErrGateClosed
	}
	s.mu.Lock()
	s.sea = true
	err := s.st.Put(store.KeyValveSea, true)
	s.mu.Unlock()
	if err != nil {
		return err
	}
	return s.bus.Publish(event.TopicSeaOpened, true)
}

func (s *Service) ReopenSea(hp HopperGate) error {
	if !hp.GateOpen() {
		return ErrGateClosed
	}
	s.mu.Lock()
	s.sea = true
	err := s.st.Put(store.KeyValveSea, true)
	s.mu.Unlock()
	if err != nil {
		return err
	}
	return s.bus.Publish(event.TopicSeaOpened, true)
}
