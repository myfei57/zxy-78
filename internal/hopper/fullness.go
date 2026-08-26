package hopper

func (s *Service) Fullness(level float64) float64 {
	capacity := s.Capacity()
	if capacity <= 0 {
		return 0
	}
	return level / capacity
}

func (s *Service) FullVerdict(level float64) bool {
	return s.Fullness(level) >= 1
}
