package drag

import "dredgeship/internal/store"

type WinchState struct {
	CableOut float64
	Angle    float64
}

func (s *Service) SetWinch(cableOut, angle float64) error {
	return s.st.Put(store.KeyDragWinch, WinchState{CableOut: cableOut, Angle: angle})
}

func (s *Service) Winch() (WinchState, bool, error) {
	var state WinchState
	ok, err := s.st.Get(store.KeyDragWinch, &state)
	return state, ok, err
}

func (s *Service) AngleLimit(angle, limit float64) bool {
	return angle > limit
}
