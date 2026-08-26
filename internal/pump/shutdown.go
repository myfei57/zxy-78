package pump

type Liftable interface {
	Lift() error
}

type ShutdownOverflow interface {
	Closed() bool
	Close() error
}

func (s *Service) Shutdown(arm Liftable, ov ShutdownOverflow) error {
	if err := ov.Close(); err != nil {
		return err
	}
	if err := s.Stop(ov); err != nil {
		return err
	}
	return arm.Lift()
}
