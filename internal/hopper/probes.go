package hopper

import "dredgeship/internal/store"

func (s *Service) Probes() map[string]float64 {
	var probes map[string]float64
	ok, err := s.st.Get(store.KeyHopperProbes, &probes)
	if err != nil || !ok {
		return map[string]float64{"bow": 0, "mid": 0, "stern": 0}
	}
	return probes
}

func (s *Service) SetProbe(name string, level float64) error {
	probes := s.Probes()
	probes[name] = level
	return s.st.Put(store.KeyHopperProbes, probes)
}

func (s *Service) AverageLevel() float64 {
	probes := s.Probes()
	if len(probes) == 0 {
		return 0
	}
	total := 0.0
	for _, level := range probes {
		total += level
	}
	return total / float64(len(probes))
}
