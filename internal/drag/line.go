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
	_ = ps.BeginLine(id)
	s.mu.Lock()
	s.active = id
	s.mu.Unlock()
	if err := s.MarkScheduled(id); err != nil {
		return err
	}
	return s.bus.Publish(event.TopicLineStarted, id)
}
