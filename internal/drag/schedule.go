package drag

import "dredgeship/internal/store"

type LineRecord struct {
	ID    string
	Count int
}

func (s *Service) MarkScheduled(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	var rec LineRecord
	ok, err := s.st.Get(store.KeyDragLine, &rec)
	if err != nil {
		return err
	}
	if !ok {
		rec = LineRecord{}
	}
	rec.ID = id
	rec.Count++
	return s.st.Put(store.KeyDragLine, rec)
}

func (s *Service) LineRecord() (LineRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var rec LineRecord
	ok, err := s.st.Get(store.KeyDragLine, &rec)
	if err != nil {
		return LineRecord{}, err
	}
	if !ok {
		return LineRecord{}, nil
	}
	return rec, nil
}
