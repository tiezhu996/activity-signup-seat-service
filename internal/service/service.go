package service

import (
	"sync"

	"eventgo/internal/store"
)

type Service struct{ store *store.Store }

func New(s *store.Store) *Service { return &Service{store: s} }

func (s *Service) BatchSignup(eventIDs []string) int {
	var wg sync.WaitGroup
	var mu sync.Mutex
	success := 0
	for _, id := range eventIDs {
		wg.Add(1)
		go func(eventID string) {
			defer wg.Done()
			if s.store.Signup(eventID) {
				mu.Lock()
				success++
				mu.Unlock()
			}
		}(id)
	}
	wg.Wait()
	return success
}
