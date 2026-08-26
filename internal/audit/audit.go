package audit

import (
	"dredgeship/internal/event"
	"dredgeship/internal/store"
	"github.com/google/uuid"
)

type Record struct {
	Seq     int64
	ID      string
	Topic   string
	Payload any
}

type Service struct {
	st  *store.Store
	bus *event.Bus
	seq int64
}

func New(st *store.Store, bus *event.Bus) (*Service, error) {
	s := &Service{st: st, bus: bus}
	var seq int64
	ok, err := st.Get(store.KeyAuditSeq, &seq)
	if err != nil {
		return nil, err
	}
	if ok {
		s.seq = seq
	}
	bus.Subscribe("", s.capture)
	return s, nil
}

func (s *Service) capture(topic string, payload any) {
	s.seq++
	rec := Record{Seq: s.seq, ID: uuid.NewString(), Topic: topic, Payload: payload}
	if err := s.st.Put(store.AuditKey(s.seq), rec); err != nil {
		return
	}
	_ = s.st.Put(store.KeyAuditSeq, s.seq)
}
