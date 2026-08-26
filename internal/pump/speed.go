package pump

func (s *Service) RateAt(speed float64) float64 {
	return s.Discharge(speed)
}

func (s *Service) TimeToFill(speed, volume float64) float64 {
	rate := s.RateAt(speed)
	if rate <= 0 {
		return 0
	}
	return volume / rate
}
