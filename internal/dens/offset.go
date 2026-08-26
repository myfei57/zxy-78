package dens

import (
	"dredgeship/internal/event"
	"dredgeship/internal/store"
)

type Baseline struct {
	Baseline float64
	Offset   float64
	Revision int
}

func (s *Service) Recalibrate(baseline float64) error {
	if err := ValidateBaseline(baseline); err != nil {
		return err
	}
	s.mu.Lock()
	s.baseline = baseline
	s.offset = baseline
	s.revision++
	rec := Baseline{Baseline: baseline, Offset: baseline, Revision: s.revision}
	err := s.st.Put(store.KeyDensBaseline, rec)
	s.mu.Unlock()
	if err != nil {
		return err
	}
	return s.bus.Publish(event.TopicBaselineSet, baseline)
}
