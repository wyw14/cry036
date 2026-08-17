package repository

import (
	"context"
	"errors"
	"sync"

	"github.com/wyw14/cry036/internal/domain"
)

type MemoryCoverStore struct {
	mu    sync.RWMutex
	slots map[string]domain.CoverSlot
}

func NewMemoryCoverStore() *MemoryCoverStore {
	return &MemoryCoverStore{slots: map[string]domain.CoverSlot{}}
}
func slotKey(category, scene string) string { return category + "\x00" + scene }
func (m *MemoryCoverStore) GetSlot(_ context.Context, category, scene string) (domain.CoverSlot, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	s, ok := m.slots[slotKey(category, scene)]
	if !ok {
		return domain.CoverSlot{CategoryID: category, Scene: scene}, nil
	}
	return s, nil
}
func (m *MemoryCoverStore) SaveSlot(_ context.Context, s domain.CoverSlot) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	k := slotKey(s.CategoryID, s.Scene)
	if current, ok := m.slots[k]; ok && current.Version+1 != s.Version {
		return errors.New("repository version conflict")
	}
	m.slots[k] = s
	return nil
}
