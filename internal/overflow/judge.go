package overflow

import "dredgeship/internal/event"

type CompartmentSource interface {
	Capacity() float64
	Compartments() map[string]float64
}

func (s *Service) JudgeFull(hp CompartmentSource, level float64) bool {
	return level >= hp.Capacity()
}

func (s *Service) WireMapRefresh() {
	s.bus.Subscribe(event.TopicMapRebuilt, func(topic string, payload any) {
		s.clearCache()
	})
}

func (s *Service) clearCache() {
	s.mu.Lock()
	s.cached = nil
	s.mu.Unlock()
}
