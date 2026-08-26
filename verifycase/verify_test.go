package verifycase

import (
	"testing"

	"dredgeship/internal/event"
	"dredgeship/internal/hopper"
	"dredgeship/internal/store"
	"dredgeship/internal/valve"
)

func TestDrgValveLatchRelease(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bus := event.New()
	hp := hopper.New(st, bus)
	vl := valve.New(st, bus)
	if err := vl.SetAlarm(hp); err != nil {
		t.Fatal(err)
	}
	if hp.CanDischarge() {
		t.Fatalf("discharge must be blocked while the alarm is active")
	}
	if err := vl.AlarmClear(hp); err != nil {
		t.Fatal(err)
	}
	if !hp.CanDischarge() {
		t.Fatalf("discharge must resume after the alarm clears")
	}
}
