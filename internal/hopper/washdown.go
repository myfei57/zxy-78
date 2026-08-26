package hopper

import (
	"time"

	"dredgeship/internal/store"
)

type WashState struct {
	Running bool
	AtNanos int64
}

func (s *Service) StartWash() error {
	s.mu.Lock()
	err := s.st.Put(store.KeyHopperWash, WashState{Running: true, AtNanos: time.Now().UnixNano()})
	s.mu.Unlock()
	return err
}

func (s *Service) StopWash() error {
	s.mu.Lock()
	err := s.st.Put(store.KeyHopperWash, WashState{Running: false, AtNanos: time.Now().UnixNano()})
	s.mu.Unlock()
	return err
}

func (s *Service) WashStatus() (WashState, error) {
	var state WashState
	ok, err := s.st.Get(store.KeyHopperWash, &state)
	if err != nil {
		return WashState{}, err
	}
	if !ok {
		return WashState{}, nil
	}
	return state, nil
}
