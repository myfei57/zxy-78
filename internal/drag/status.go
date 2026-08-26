package drag

type View struct {
	Lowered    bool
	Depth      int
	ActiveLine string
}

func (s *Service) View() View {
	s.mu.Lock()
	defer s.mu.Unlock()
	return View{Lowered: s.lowered, Depth: s.depth, ActiveLine: s.active}
}
