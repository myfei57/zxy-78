package valve

import (
	"math"

	"dredgeship/internal/store"
)

type Stroke struct {
	Position float64
	Target   float64
}

func (s *Service) Stroke() (Stroke, bool, error) {
	var state Stroke
	ok, err := s.st.Get(store.KeyValveStroke, &state)
	return state, ok, err
}

func (s *Service) SetStroke(position, target float64) error {
	return s.st.Put(store.KeyValveStroke, Stroke{Position: position, Target: target})
}

func (s *Service) StrokeVerdict(position, target float64) string {
	delta := math.Abs(position - target)
	if delta <= 2 {
		return "seated"
	}
	return "traveling"
}
