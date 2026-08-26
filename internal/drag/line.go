package drag

import (
	"errors"

	"dredgeship/internal/event"
)

type LineSource interface {
	BeginLine(id string) error
	Latch() bool
}

var ErrLatched = errors.New("drag: previous survey line still latched")

func (s *Service) NextLine(ps LineSource, id string) error {
	if ps.Latch() {
		return ErrLatched
	}
	if err := ps.BeginLine(id); err != nil {
		return err
	}
	s.mu.Lock()
	s.active = id
	s.mu.Unlock()
	if err := s.MarkScheduled(id); err != nil {
		return err
	}
	return s.bus.Publish(event.TopicLineStarted, id)
}
