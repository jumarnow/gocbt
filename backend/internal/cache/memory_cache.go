package cache

import (
	"sync"
	"time"
)

type cacheItem struct {
	value     any
	expiresAt time.Time
}

// Store defines a lightweight cache interface so Redis can be plugged in later if needed.
type Store interface {
	Get(key string) (any, bool)
	Set(key string, value any, ttl time.Duration)
	Delete(key string)
}

// MemoryStore is an in-process TTL cache optimized for single-node low-RAM VPS deployments.
type MemoryStore struct {
	mu    sync.RWMutex
	items map[string]cacheItem
}

func NewMemoryStore() *MemoryStore {
	s := &MemoryStore{
		items: make(map[string]cacheItem),
	}
	go s.cleanupLoop()
	return s
}

func (s *MemoryStore) Get(key string) (any, bool) {
	s.mu.RLock()
	item, ok := s.items[key]
	s.mu.RUnlock()
	if !ok {
		return nil, false
	}
	if time.Now().After(item.expiresAt) {
		s.Delete(key)
		return nil, false
	}
	return item.value, true
}

func (s *MemoryStore) Set(key string, value any, ttl time.Duration) {
	s.mu.Lock()
	s.items[key] = cacheItem{
		value:     value,
		expiresAt: time.Now().Add(ttl),
	}
	s.mu.Unlock()
}

func (s *MemoryStore) Delete(key string) {
	s.mu.Lock()
	delete(s.items, key)
	s.mu.Unlock()
}

func (s *MemoryStore) cleanupLoop() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		now := time.Now()
		s.mu.Lock()
		for k, item := range s.items {
			if now.After(item.expiresAt) {
				delete(s.items, k)
			}
		}
		s.mu.Unlock()
	}
}
