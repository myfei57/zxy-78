package state

import (
	"time"

	"dredgeship/internal/dens"
	"dredgeship/internal/drag"
	"dredgeship/internal/event"
	"dredgeship/internal/hopper"
	"dredgeship/internal/jet"
	"dredgeship/internal/overflow"
	"dredgeship/internal/pos"
	"dredgeship/internal/pump"
	"dredgeship/internal/store"
	"dredgeship/internal/valve"
)

type Service struct {
	st       *store.Store
	bus      *event.Bus
	pump     *pump.Service
	drag     *drag.Service
	jet      *jet.Service
	valve    *valve.Service
	hopper   *hopper.Service
	overflow *overflow.Service
	pos      *pos.Service
	dens     *dens.Service
}

func New(st *store.Store, bus *event.Bus, pu *pump.Service, dr *drag.Service, jt *jet.Service, vl *valve.Service, hp *hopper.Service, ov *overflow.Service, ps *pos.Service, ds *dens.Service) *Service {
	return &Service{
		st:       st,
		bus:      bus,
		pump:     pu,
		drag:     dr,
		jet:      jt,
		valve:    vl,
		hopper:   hp,
		overflow: ov,
		pos:      ps,
		dens:     ds,
	}
}

func (s *Service) Snapshot() (View, error) {
	keys := []string{
		store.KeyPumpState,
		store.KeyJetOpen,
		store.KeyValveSea,
		store.KeyHopperGate,
		store.KeyHopperMap,
		store.KeyHopperRelease,
		store.KeyOverflowGate,
		store.KeyPosLatch,
		store.KeyDensBaseline,
		store.KeyPumpCurve,
		store.KeyDragLower,
	}
	if _, err := s.st.SnapshotKeys(keys); err != nil {
		return View{}, err
	}
	_ = s.bus.Publish(event.TopicSnapshot, len(keys))
	return View{
		AtNanos:  time.Now().UnixNano(),
		Pump:     s.pump.View(),
		Drag:     s.drag.View(),
		Jet:      s.jet.View(),
		Valve:    s.valve.View(),
		Hopper:   s.hopper.View(),
		Overflow: s.overflow.View(),
		Pos:      s.pos.View(),
		Dens:     s.dens.View(),
	}, nil
}
