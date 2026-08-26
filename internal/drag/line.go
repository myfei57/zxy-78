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
	// BeginLine persists the survey-line latch. If the progress save fails we
	// must abort here: the line is not started, and we must not publish
	// TopicLineStarted (which would make the console report success) or bump the
	// scheduled count. Otherwise the in-memory latch stays wedged true and every
	// subsequent line fails with ErrLatched while the operator sees no error.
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
