package store

import (
	"fmt"
	"sort"
	"sync"
	"time"

	"eventlog/internal/model"
)

type MemoryStore struct {
	mu     sync.RWMutex
	events []model.Event
	nextID int
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		events: make([]model.Event, 0),
		nextID: 1,
	}
}

func (s *MemoryStore) Create(eventType, source, message string) model.Event {
	s.mu.Lock()
	defer s.mu.Unlock()

	event := model.Event{
		ID:        fmt.Sprintf("evt_%03d", s.nextID),
		Timestamp: time.Now().UTC(),
		Type:      eventType,
		Source:    source,
		Message:   message,
	}
	s.nextID++
	s.events = append(s.events, event)
	return event
}

func (s *MemoryStore) List(typeFilter string) []model.Event {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]model.Event, 0, len(s.events))
	for _, e := range s.events {
		if typeFilter == "" || e.Type == typeFilter {
			result = append(result, e)
		}
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Timestamp.After(result[j].Timestamp)
	})

	return result
}
