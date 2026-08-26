package pos

import (
	"dredgeship/internal/event"
	"dredgeship/internal/store"
)

type LineRecord struct {
	Active string
	Done   int
}

func (s *Service) LineDone() error {
	s.mu.Lock()
	s.done++
	s.latch = false
	err := s.st.Put(store.KeyPosLatch, false)
	line := LineRecord{Active: s.active, Done: s.done}
	s.mu.Unlock()
	if err != nil {
		return err
	}
	_ = s.st.Put(store.KeyPosLine, line)
	return s.bus.Publish(event.TopicLineDone, s.done)
}

func (s *Service) DoneLines() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.done
}

func (s *Service) ActiveLine() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.active
}
