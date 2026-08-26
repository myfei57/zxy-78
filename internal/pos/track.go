package pos

type Track struct {
	Total  int
	Closed int
	Open   int
}

func (s *Service) Track() Track {
	s.mu.Lock()
	defer s.mu.Unlock()
	open := 0
	if s.latch {
		open = 1
	}
	return Track{Total: s.done + open, Closed: s.done, Open: open}
}
