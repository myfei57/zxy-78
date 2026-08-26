package pos

import (
	"math"

	"dredgeship/internal/store"
)

type Waypoint struct {
	Name string
	Lat  float64
	Lon  float64
}

func (s *Service) SetWaypoint(name string, lat, lon float64) error {
	return s.st.Put(store.KeyPosWaypoint, Waypoint{Name: name, Lat: lat, Lon: lon})
}

func (s *Service) Waypoint() (Waypoint, bool, error) {
	var wp Waypoint
	ok, err := s.st.Get(store.KeyPosWaypoint, &wp)
	return wp, ok, err
}

func (s *Service) DistanceTo(lat, lon float64) (float64, bool, error) {
	wp, ok, err := s.Waypoint()
	if err != nil {
		return 0, false, err
	}
	if !ok {
		return 0, false, nil
	}
	return math.Hypot(wp.Lat-lat, wp.Lon-lon), true, nil
}
