package overflow

func (s *Service) Flow(level, rate float64) float64 {
	if s.Closed() {
		return 0
	}
	return level * rate * 0.02
}

func (s *Service) SpillVerdict(level, capacity float64) bool {
	return level > capacity*0.95 && !s.Closed()
}

func (s *Service) Residual(level float64) float64 {
	if level <= 0 {
		return 0
	}
	return level * 0.6
}
