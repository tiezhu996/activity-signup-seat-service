package store

import (
	"fmt"
	"sync"

	"eventgo/internal/model"
)

type Store struct {
	mu     sync.Mutex
	events map[string]*model.Event
}

func New() *Store { return &Store{events: map[string]*model.Event{}} }

func (s *Store) CreateEvent(e model.Event) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if e.ID == "" {
		return fmt.Errorf("event id required")
	}
	if e.Quota < 0 {
		return fmt.Errorf("negative quota")
	}
	c := e
	s.events[e.ID] = &c
	return nil
}

func (s *Store) Signup(eventID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	ev, ok := s.events[eventID]
	if !ok {
		return false
	}
	if !model.CanSignup(ev.Quota, ev.Signups) {
		return false
	}
	ev.Signups++
	return true
}

func (s *Store) SignupCount(id string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	ev, ok := s.events[id]
	if !ok {
		return 0
	}
	return ev.Signups
}

func (s *Store) TotalSignups() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	total := 0
	for _, ev := range s.events {
		total += ev.Signups
	}
	return total
}

func (s *Store) EventCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.events)
}
