package drag

import (
	"errors"
	"testing"

	"dredgeship/internal/event"
	"dredgeship/internal/store"
)

type fakeLineSource struct {
	beginErr error
	latched  bool
	begun    int
}

func (f *fakeLineSource) BeginLine(id string) error {
	f.begun++
	return f.beginErr
}

func (f *fakeLineSource) Latch() bool { return f.latched }

func newTestStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.New("")
	if err != nil {
		t.Fatalf("store.New: %v", err)
	}
	t.Cleanup(func() { _ = st.Delete(store.KeyDragLine) })
	return st
}

// NextLine must abort when BeginLine fails to persist. It must not publish
// TopicLineStarted (which makes the console report success) and must not mark
// the line scheduled. The operator must see the failure.
func TestNextLineBeginFailureAborts(t *testing.T) {
	st := newTestStore(t)
	bus := event.New()
	seen := 0
	bus.Subscribe(event.TopicLineStarted, func(topic string, payload any) {
		seen++
	})
	s := New(st, bus)
	ps := &fakeLineSource{beginErr: store.ErrReadOnly}

	err := s.NextLine(ps, "L-1")
	if err == nil {
		t.Fatalf("NextLine: want error from failed begin, got nil")
	}
	if !errors.Is(err, store.ErrReadOnly) {
		t.Fatalf("NextLine: want ErrReadOnly propagated, got %v", err)
	}
	if seen != 0 {
		t.Fatalf("TopicLineStarted published %d time(s); the line was reported started", seen)
	}
	if got := s.ActiveLine(); got != "" {
		t.Fatalf("active line = %q, want empty after aborted start", got)
	}
}

// NextLine propagates the latch error from the line source so the operator sees
// why the line did not start.
func TestNextLinePropagatesLatchError(t *testing.T) {
	st := newTestStore(t)
	bus := event.New()
	s := New(st, bus)
	ps := &fakeLineSource{beginErr: ErrLatched, latched: true}

	if err := s.NextLine(ps, "L-1"); !errors.Is(err, ErrLatched) {
		t.Fatalf("NextLine: want ErrLatched, got %v", err)
	}
	if ps.begun != 1 {
		t.Fatalf("BeginLine called %d time(s), want 1", ps.begun)
	}
}

// Happy path: a successful begin publishes the started event and records the line.
func TestNextLineSuccess(t *testing.T) {
	st := newTestStore(t)
	bus := event.New()
	seen := 0
	bus.Subscribe(event.TopicLineStarted, func(topic string, payload any) {
		seen++
	})
	s := New(st, bus)
	ps := &fakeLineSource{}

	if err := s.NextLine(ps, "L-1"); err != nil {
		t.Fatalf("NextLine: %v", err)
	}
	if seen != 1 {
		t.Fatalf("TopicLineStarted published %d time(s), want 1", seen)
	}
	if got := s.ActiveLine(); got != "L-1" {
		t.Fatalf("active line = %q, want L-1", got)
	}
	rec, err := s.LineRecord()
	if err != nil {
		t.Fatalf("LineRecord: %v", err)
	}
	if rec.ID != "L-1" || rec.Count != 1 {
		t.Fatalf("line record = %+v, want {L-1 1}", rec)
	}
}
