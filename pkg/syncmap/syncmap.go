// Package syncmap provides a string-keyed map that is safe for concurrent use.
//
// The service-wide instance registries (clients, event clients and kill
// channels) are read and written from HTTP handlers, whatsmeow event
// goroutines and reconnect goroutines at the same time. A plain Go map in
// that position aborts the whole process with "concurrent map read and map
// write", taking every connected instance down with it.
package syncmap

import "sync"

// Map is a string-keyed map guarded by a read/write mutex. The zero value is
// not usable; create one with New.
type Map[V any] struct {
	mu    sync.RWMutex
	items map[string]V
}

// New returns an empty Map.
func New[V any]() *Map[V] {
	return &Map[V]{items: make(map[string]V)}
}

// Get returns the value stored under key, or the zero value of V when there
// is none, like indexing a plain map.
func (m *Map[V]) Get(key string) V {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.items[key]
}

// Lookup returns the value stored under key and whether it was present.
func (m *Map[V]) Lookup(key string) (V, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	value, ok := m.items[key]
	return value, ok
}

// Set stores value under key.
func (m *Map[V]) Set(key string, value V) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.items[key] = value
}

// Delete removes key.
func (m *Map[V]) Delete(key string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.items, key)
}
