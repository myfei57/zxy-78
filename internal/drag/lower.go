package drag

import (
	"errors"

	"dredgeship/internal/event"
	"dredgeship/internal/store"
)

type PumpStateSource interface {
	Persist() error
	Reload() error
	Depth() int
	Persisted() bool
}

var ErrStateMissing = errors.New("drag: pump state not persisted")

type LowerRecord struct {
	Depth   int
	Lowered bool
}

func (s *Service) Lower(pu PumpStateSource) error {
	if err := pu.Persist(); err != nil {
		return err
	}
	if !pu.Persisted() {
		return ErrStateMissing
	}
	s.mu.Lock()
	s.lowered = true
	s.depth = pu.Depth()
	rec := LowerRecord{Depth: s.depth, Lowered: true}
	err := s.st.Put(store.KeyDragLower, rec)
	s.mu.Unlock()
	if err != nil {
		return err
	}
	return s.bus.Publish(event.TopicLowered, s.depth)
}

func (s *Service) Restart(pu PumpStateSource) error {
	if err := pu.Reload(); err != nil {
		return err
	}
	return s.Lower(pu)
}
