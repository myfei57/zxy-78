package jet

func (s *Service) Pressure(flow float64) float64 {
	if !s.Open() {
		return 0
	}
	return 30 + flow*0.4
}

func (s *Service) NozzleState() map[string]any {
	return map[string]any{"open": s.Open(), "pressure": 30}
}
