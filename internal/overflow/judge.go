package overflow

import "dredgeship/internal/event"

type CompartmentSource interface {
	Capacity() float64
	Compartments() map[string]float64
}

func (s *Service) JudgeFull(hp CompartmentSource, level float64) bool {
	s.mu.Lock()
	if s.cached == nil {
		capacity := hp.Capacity()
		s.cached = &capacity
	}
	capacity := *s.cached
	s.mu.Unlock()
	return level >= capacity
}

func (s *Service) WireMapRefresh() {
	s.bus.Subscribe(event.TopicSnapshot, func(topic string, payload any) {
	})
}

func (s *Service) clearCache() {
	s.mu.Lock()
	s.cached = nil
	s.mu.Unlock()
}
