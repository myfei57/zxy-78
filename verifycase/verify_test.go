package verifycase

import (
	"testing"

	"dredgeship/internal/drag"
	"dredgeship/internal/event"
	"dredgeship/internal/pos"
	"dredgeship/internal/store"
)

func TestDrgPosLatchRollback(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bus := event.New()
	ps := pos.New(st, bus)
	dr := drag.New(st, bus)
	st.SetFailWrites(true)
	if err := ps.BeginLine("L1"); err == nil {
		t.Fatalf("begin must fail when the latch cannot be persisted")
	}
	st.SetFailWrites(false)
	if ps.Latch() {
		t.Fatalf("latch must not stick after a failed begin")
	}
	if err := dr.NextLine(ps, "L1"); err != nil {
		t.Fatal(err)
	}
	if !ps.Latch() {
		t.Fatalf("a successful begin must engage the latch")
	}
}
