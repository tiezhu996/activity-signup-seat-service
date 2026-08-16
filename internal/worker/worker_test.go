package worker

import (
	"testing"

	"eventgo/internal/model"
	"eventgo/internal/store"
)

func TestRun(t *testing.T) {
	s := store.New()
	_ = s.CreateEvent(model.Event{ID: "e", Quota: 2})
	s.Signup("e")
	if got := New(s).Run(); got != 1 {
		t.Fatalf("total=%d want 1", got)
	}
}
