package service

import (
	"testing"

	"eventgo/internal/model"
	"eventgo/internal/store"
)

func TestBatchSignup(t *testing.T) {
	st := store.New()
	_ = st.CreateEvent(model.Event{ID: "a", Quota: 2})
	_ = st.CreateEvent(model.Event{ID: "b", Quota: 2})
	s := New(st)
	ids := []string{"a", "a", "b", "b", "a"}
	if got := s.BatchSignup(ids); got != 4 {
		t.Fatalf("signed=%d want 4", got)
	}
	if st.TotalSignups() != 4 {
		t.Fatalf("total=%d want 4", st.TotalSignups())
	}
}
