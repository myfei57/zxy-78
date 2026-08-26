package dens

import (
	"errors"

	"dredgeship/internal/store"
)

var ErrBaselineOutOfRange = errors.New("dens: baseline out of range")

func ValidateBaseline(baseline float64) error {
	if baseline < 900 || baseline > 1300 {
		return ErrBaselineOutOfRange
	}
	return nil
}

func (s *Service) Reload() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	var base Baseline
	ok, err := s.st.Get(store.KeyDensBaseline, &base)
	if err != nil {
		return err
	}
	if ok {
		s.baseline = base.Baseline
		s.offset = base.Offset
		s.revision = base.Revision
	}
	return nil
}
