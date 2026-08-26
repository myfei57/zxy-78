package store

type Stats struct {
	Dir   string
	Keys  int
	Bytes int64
}

func (s *Store) Stats() Stats {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var size int64
	for _, raw := range s.data {
		size += int64(len(raw))
	}
	return Stats{Dir: s.dir, Keys: len(s.data), Bytes: size}
}
