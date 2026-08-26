package pos

import (
	"sync"

	"dredgeship/internal/event"
	"dredgeship/internal/store"
)

type Service struct {
	st     *store.Store
	bus    *event.Bus
	mu     sync.Mutex
	latch  bool
	active string
	done   int
}

func New(st *store.Store, bus *event.Bus) *Service {
	s := &Service{st: st, bus: bus}
	var latch bool
	if ok, err := st.Get(store.KeyPosLatch, &latch); err == nil && ok {
		s.latch = latch
	}
	var line LineRecord
	if ok, err := st.Get(store.KeyPosLine, &line); err == nil && ok {
		s.active = line.Active
		s.done = line.Done
	}
	return s
}
