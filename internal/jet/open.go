package jet

import (
	"dredgeship/internal/event"
	"dredgeship/internal/store"
)

func (s *Service) OpenJet() error {
	s.mu.Lock()
	s.open = true
	err := s.st.Put(store.KeyJetOpen, true)
	s.mu.Unlock()
	if err != nil {
		return err
	}
	return s.bus.Publish(event.TopicJetOpened, true)
}

func (s *Service) Close() error {
	s.mu.Lock()
	s.open = false
	err := s.st.Put(store.KeyJetOpen, false)
	s.mu.Unlock()
	if err != nil {
		return err
	}
	return nil
}

func (s *Service) Reload() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	var open bool
	ok, err := s.st.Get(store.KeyJetOpen, &open)
	if err != nil {
		return err
	}
	if ok {
		s.open = open
	}
	return nil
}
