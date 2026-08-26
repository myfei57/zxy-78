package pump

type Liftable interface {
	Lift() error
}

type ShutdownOverflow interface {
	Closed() bool
	Close() error
}

func (s *Service) Shutdown(arm Liftable, ov ShutdownOverflow) error {
	if err := arm.Lift(); err != nil {
		return err
	}
	if err := ov.Close(); err != nil {
		return err
	}
	return s.Stop(ov)
}
