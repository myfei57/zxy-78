package drag

import (
	"dredgeship/internal/event"
	"dredgeship/internal/store"
)

type LiftRecord struct {
	Lifted bool
}

func (s *Service) Lift() error {
	s.mu.Lock()
	s.lowered = false
	rec := LiftRecord{Lifted: false}
	err := s.st.Put(store.KeyDragLift, rec)
	s.mu.Unlock()
	if err != nil {
		return err
	}
	return s.bus.Publish(event.TopicLifted, true)
}
