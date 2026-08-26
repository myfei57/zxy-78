package hopper

import (
	"dredgeship/internal/event"
)

type DischargeSource interface {
	Discharge(speed float64) float64
}

func (s *Service) EstimateLevel(pu DischargeSource, speed float64) float64 {
	s.mu.Lock()
	if value, ok := s.cache[speed]; ok {
		s.mu.Unlock()
		return value * s.factor
	}
	s.mu.Unlock()
	value := pu.Discharge(speed)
	s.mu.Lock()
	s.cache[speed] = value
	s.mu.Unlock()
	return value * s.factor
}

func (s *Service) WireCurveRefresh() {
	s.bus.Subscribe(event.TopicCurveSet, func(topic string, payload any) {
		s.mu.Lock()
		s.cache = map[float64]float64{}
		s.mu.Unlock()
	})
}
