package journal

import (
	"github.com/wyw14/cry-139/internal/model"
	"sync"
)

type Store struct {
	mu     sync.Mutex
	events []model.Event
}

func NewStore() *Store {
	return &Store{events: make([]model.Event, 0, 16)}
}

func (s *Store) Append(event model.Event) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = append(s.events, event)
}

func (s *Store) Events() []model.Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := make([]model.Event, len(s.events))
	copy(result, s.events)
	return result
}

func (s *Store) Len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.events)
}
