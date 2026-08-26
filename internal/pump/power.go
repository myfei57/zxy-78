package pump

func (s *Service) Power(speed, head float64) float64 {
	flow := s.Discharge(speed)
	return flow * head * 0.11
}

func (s *Service) PowerFactor(power, rated float64) float64 {
	if rated <= 0 {
		return 0
	}
	return power / rated
}

func (s *Service) Overload(power, rated float64) bool {
	return s.PowerFactor(power, rated) > 1.1
}
