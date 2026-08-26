package hopper

import "dredgeship/internal/store"

type View struct {
	GateOpen         bool
	Compartments     int
	Capacity         float64
	DischargeBlocked bool
}

func (s *Service) View() View {
	s.mu.Lock()
	gate := s.gate
	compartments := len(s.maps)
	capacity := 0.0
	for _, value := range s.maps {
		capacity += value
	}
	s.mu.Unlock()
	var released bool
	ok, err := s.st.Get(store.KeyHopperRelease, &released)
	blocked := err == nil && ok && !released
	return View{
		GateOpen:         gate,
		Compartments:     compartments,
		Capacity:         capacity,
		DischargeBlocked: blocked,
	}
}
