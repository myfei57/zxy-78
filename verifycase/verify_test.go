package verifycase

import (
	"testing"

	"dredgeship/internal/event"
	"dredgeship/internal/hopper"
	"dredgeship/internal/store"
	"dredgeship/internal/valve"
)

func TestDrgHopperValveOrder(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bus := event.New()
	hp := hopper.New(st, bus)
	vl := valve.New(st, bus)
	if err := vl.OpenSea(hp); err == nil {
		t.Fatalf("sea valve must stay closed while the hopper gate is shut")
	}
	if err := hp.Gate(); err != nil {
		t.Fatal(err)
	}
	if err := vl.OpenSea(hp); err != nil {
		t.Fatal(err)
	}
	if err := hp.CloseGate(); err != nil {
		t.Fatal(err)
	}
	if err := vl.ReopenSea(hp); err == nil {
		t.Fatalf("re-discharge must also wait for the hopper gate")
	}
	if err := hp.Gate(); err != nil {
		t.Fatal(err)
	}
	if err := vl.ReopenSea(hp); err != nil {
		t.Fatal(err)
	}
}
