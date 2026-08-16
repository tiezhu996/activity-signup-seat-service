package service

import (
	"sync"
	"sync/atomic"

	"eventgo/internal/store"
)

type Service struct{ store *store.Store }

func New(s *store.Store) *Service { return &Service{store: s} }

func (s *Service) BatchSignup(eventIDs []string) int {
	var wg sync.WaitGroup
	var success int64
	for _, id := range eventIDs {
		wg.Add(1)
		go func(eventID string) {
			defer wg.Done()
			if s.store.Signup(eventID) {
				atomic.AddInt64(&success, 1)
			}
		}(id)
	}
	wg.Wait()
	return int(success)
}
