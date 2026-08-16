package store

import (
	"testing"

	"eventgo/internal/model"
)

func TestSignupRejectsWhenFull(t *testing.T) {
	s := New()
	_ = s.CreateEvent(model.Event{ID: "evt", Quota: 2})
	if !s.Signup("evt") || !s.Signup("evt") {
		t.Fatal("first two signups should succeed")
	}
	if s.Signup("evt") {
		t.Fatal("third signup should be rejected when full")
	}
	if s.SignupCount("evt") != 2 {
		t.Fatalf("count=%d want 2", s.SignupCount("evt"))
	}
}
