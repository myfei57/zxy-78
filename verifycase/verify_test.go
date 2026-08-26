package verifycase

import (
	"testing"

	"dredgeship/internal/drag"
	"dredgeship/internal/event"
	"dredgeship/internal/overflow"
	"dredgeship/internal/pump"
	"dredgeship/internal/store"
)

func TestDrgStopOrder(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bus := event.New()
	pu := pump.New(st, bus)
	dr := drag.New(st, bus)
	ov := overflow.New(st, bus)
	if err := pu.Shutdown(dr, ov); err != nil {
		t.Fatal(err)
	}
	liftIdx := -1
	stopIdx := -1
	for i, rec := range bus.Records() {
		switch rec.Topic {
		case event.TopicLifted:
			liftIdx = i
		case event.TopicPumpStopped:
			stopIdx = i
		}
	}
	if liftIdx == -1 || stopIdx == -1 {
		t.Fatalf("shutdown must lift the arm and stop the pump")
	}
	if liftIdx > stopIdx {
		t.Fatalf("the arm must lift before the pump stops")
	}
}
