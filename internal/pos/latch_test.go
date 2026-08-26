package pos

import (
	"errors"
	"testing"

	"dredgeship/internal/event"
	"dredgeship/internal/store"
)

func newTestStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.New("")
	if err != nil {
		t.Fatalf("store.New: %v", err)
	}
	t.Cleanup(func() { _ = st.Delete(store.KeyPosLatch) })
	return st
}

// BeginLine must surface a persistence failure rather than flipping the
// in-memory latch. Otherwise the operator sees no error, the line looks
// started, and every later line wedges on ErrLatched.
func TestBeginLinePersistFailureNotLatched(t *testing.T) {
	st := newTestStore(t)
	bus := event.New()
	s := New(st, bus)

	st.SetFailWrites(true)
	err := s.BeginLine("L-1")
	if err == nil {
		t.Fatalf("BeginLine: want error from failed save, got nil")
	}
	if !errors.Is(err, store.ErrReadOnly) {
		t.Fatalf("BeginLine: want ErrReadOnly, got %v", err)
	}

	// The latch must stay clear so the next line is not wedged.
	if s.Latch() {
		t.Fatalf("latch flipped true despite failed save; next line would wedge")
	}
	if got := s.ActiveLine(); got != "" {
		t.Fatalf("active line = %q, want empty after failed save", got)
	}

	// Once writes succeed again, the next line must start normally.
	st.SetFailWrites(false)
	if err := s.BeginLine("L-2"); err != nil {
		t.Fatalf("BeginLine after recovery: %v", err)
	}
	if !s.Latch() {
		t.Fatalf("latch not set after successful BeginLine")
	}
	if got := s.ActiveLine(); got != "L-2" {
		t.Fatalf("active line = %q, want L-2", got)
	}
}

// A recovered latch (loaded from disk) must still block a new line.
func TestBeginLineBlockedWhenLatched(t *testing.T) {
	st := newTestStore(t)
	bus := event.New()
	s := New(st, bus)

	if err := s.BeginLine("L-1"); err != nil {
		t.Fatalf("BeginLine L-1: %v", err)
	}
	if err := s.BeginLine("L-2"); !errors.Is(err, ErrLatched) {
		t.Fatalf("BeginLine L-2: want ErrLatched, got %v", err)
	}
}
