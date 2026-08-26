package drag

import "dredgeship/internal/event"

type DensitySource interface {
	Offset() float64
	Revision() int
}

type Verdict struct {
	Level      string
	Efficiency float64
}

func (s *Service) Head(ds DensitySource, reading float64) Verdict {
	s.mu.Lock()
	if !s.offsetSet {
		s.offsetCache = ds.Offset()
		s.offsetSet = true
	}
	offset := s.offsetCache
	s.mu.Unlock()
	efficiency := reading - offset
	level := "low"
	if efficiency >= s.threshold {
		level = "high"
	}
	return Verdict{Level: level, Efficiency: efficiency}
}

func (s *Service) WireBaselineRefresh() {
	s.bus.Subscribe(event.TopicBaselineSet, func(topic string, payload any) {
		s.mu.Lock()
		s.offsetSet = false
		s.mu.Unlock()
	})
}
