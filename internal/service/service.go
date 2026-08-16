package service

import (
	"sync"

	"eventgo/internal/store"
)

type Service struct{ store *store.Store }

func New(s *store.Store) *Service { return &Service{store: s} }

func (s *Service) BatchSignup(eventIDs []string) int {
	var wg sync.WaitGroup
	success := 0
	for _, id := range eventIDs {
		go func(eventID string) {
			wg.Add(1)
			defer wg.Done()
			if s.store.Signup(eventID) {
				success++
			}
		}(id)
	}
	wg.Wait()
	return success
}
