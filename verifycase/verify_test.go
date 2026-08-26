package verifycase

import (
	"testing"

	"dredgeship/internal/event"
	"dredgeship/internal/hopper"
	"dredgeship/internal/pump"
	"dredgeship/internal/store"
)

func TestDrgPumpSpeedBaselineFresh(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bus := event.New()
	pu := pump.New(st, bus)
	hp := hopper.New(st, bus)
	first := hp.EstimateLevel(pu, 100)
	if first != 150 {
		t.Fatalf("expected level 150 before recalibration, got %v", first)
	}
	if err := pu.RecalibrateCurve(2, 0); err != nil {
		t.Fatal(err)
	}
	second := hp.EstimateLevel(pu, 100)
	if second != 300 {
		t.Fatalf("level estimate must follow the fresh curve, got %v", second)
	}
}
