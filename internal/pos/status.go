package pos

type View struct {
	Latch     bool
	Active    string
	DoneLines int
}

func (s *Service) View() View {
	s.mu.Lock()
	defer s.mu.Unlock()
	return View{Latch: s.latch, Active: s.active, DoneLines: s.done}
}
