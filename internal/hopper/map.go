package hopper

import (
	"dredgeship/internal/event"
	"dredgeship/internal/store"
)

func (s *Service) Compartments() map[string]float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[string]float64, len(s.maps))
	for key, value := range s.maps {
		out[key] = value
	}
	return out
}

func (s *Service) Capacity() float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	total := 0.0
	for _, value := range s.maps {
		total += value
	}
	return total
}

func (s *Service) Rebuild(compartments map[string]float64) error {
	s.mu.Lock()
	s.maps = make(map[string]float64, len(compartments))
	for key, value := range compartments {
		s.maps[key] = value
	}
	err := s.st.Put(store.KeyHopperMap, s.maps)
	s.mu.Unlock()
	if err != nil {
		return err
	}
	return s.bus.Publish(event.TopicMapRebuilt, len(s.maps))
}
