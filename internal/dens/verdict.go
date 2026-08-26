package dens

func (s *Service) Efficiency(reading float64) float64 {
	return reading - s.Offset()
}

func (s *Service) VerdictOf(reading float64) string {
	if s.Efficiency(reading) >= 100 {
		return "high"
	}
	return "low"
}
