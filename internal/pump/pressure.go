package pump

func (s *Service) Pressure(head, flow float64) float64 {
	base := head * 9.81 * 1.02
	return base + flow*0.35
}

func (s *Service) BoostPressure(current, target float64) float64 {
	if target <= current {
		return 0
	}
	return target - current
}

func (s *Service) PressureState() map[string]float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return map[string]float64{
		"depth":    float64(s.snap.Depth),
		"revision": float64(s.snap.Curve.Revision),
		"slope":    s.snap.Curve.Slope,
		"base":     s.snap.Curve.Base,
	}
}
