package verifycase

import (
	"testing"

	"dredgeship/internal/event"
	"dredgeship/internal/hopper"
	"dredgeship/internal/overflow"
	"dredgeship/internal/store"
)

func TestDrgHopperMapFresh(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bus := event.New()
	hp := hopper.New(st, bus)
	ov := overflow.New(st, bus)
	if err := hp.Rebuild(map[string]float64{"bow": 10}); err != nil {
		t.Fatal(err)
	}
	if !ov.JudgeFull(hp, 12) {
		t.Fatalf("expected full with a 10-unit hopper at level 12")
	}
	if err := hp.Rebuild(map[string]float64{"bow": 30, "mid": 30}); err != nil {
		t.Fatal(err)
	}
	if ov.JudgeFull(hp, 50) {
		t.Fatalf("fullness must follow the rebuilt compartment map")
	}
}
