package drag

func (s *Service) HeadPressure(depth int, density float64) float64 {
	return float64(depth) * density * 0.00981
}

func (s *Service) SuctionPressure(head float64) float64 {
	if head > 12 {
		return head - 12
	}
	return 0
}
