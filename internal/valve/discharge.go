package valve

func (s *Service) DischargeReady(hp interface{ CanDischarge() bool }) bool {
	return !s.AlarmActive() && hp.CanDischarge()
}
