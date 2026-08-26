package pump

import (
	"dredgeship/internal/event"
	"dredgeship/internal/store"
)

type Curve struct {
	Slope    float64
	Base     float64
	Revision int
}

func (s *Service) Discharge(speed float64) float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.snap.Curve.Slope*speed + s.snap.Curve.Base
}

func (s *Service) CurveView() Curve {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.snap.Curve
}

func (s *Service) RecalibrateCurve(slope, base float64) error {
	s.mu.Lock()
	s.snap.Curve.Slope = slope
	s.snap.Curve.Base = base
	s.snap.Curve.Revision++
	err := s.st.Put(store.KeyPumpCurve, s.snap.Curve)
	s.mu.Unlock()
	if err != nil {
		return err
	}
	return s.bus.Publish(event.TopicSnapshot, s.snap.Curve.Revision)
}
