package verifycase

import (
	"testing"

	"dredgeship/internal/dens"
	"dredgeship/internal/drag"
	"dredgeship/internal/event"
	"dredgeship/internal/store"
)

func TestDrgDensBaselineFresh(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bus := event.New()
	ds := dens.New(st, bus)
	dr := drag.New(st, bus)
	first := dr.Head(ds, 1100)
	if first.Level != "high" {
		t.Fatalf("expected high efficiency before recalibration, got %s", first.Level)
	}
	if err := ds.Recalibrate(1090); err != nil {
		t.Fatal(err)
	}
	second := dr.Head(ds, 1100)
	if second.Level != "low" {
		t.Fatalf("head must use the fresh density offset, got %s", second.Level)
	}
}
