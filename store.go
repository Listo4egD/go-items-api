package main

import (
	"errors"
	"sync"
	"time"
)

type Item struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type Store struct {
	mu    sync.RWMutex
	items map[string]Item
}

func NewStore() *Store {
	return &Store{items: make(map[string]Item)}
}

func (s *Store) Create(name string) (Item, error) {
	if len(name) == 0 {
		return Item{}, errors.New("item name is empty")
	}

	item := Item{
		ID:        generateShortID(),
		Name:      name,
		CreatedAt: time.Now(),
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[item.ID] = item

	return item, nil
}

func (s *Store) Get(id string) (Item, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	item, ok := s.items[id]

	return item, ok
}

func (s *Store) List(limit int) []Item {
	if limit <= 0 {
		limit = 10
	}

	if limit > 1000 {
		limit = 1000
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]Item, 0, len(s.items))
	for _, item := range s.items {
		if len(result) >= limit {
			break
		}

		result = append(result, item)
	}

	return result
}

func (s *Store) Delete(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, ok := s.items[id]

	if !ok {
		return false
	}

	delete(s.items, id)

	return true
}
