package application

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry036/internal/domain"
)

var ErrIdempotencyConflict = errors.New("idempotency key already used for different repair")

type CoverStore interface {
	GetSlot(context.Context, string, string) (domain.CoverSlot, error)
	SaveSlot(context.Context, domain.CoverSlot) error
}
type Clock func() time.Time
type CoverGovernance struct {
	store   CoverStore
	now     Clock
	mu      sync.Mutex
	repairs map[string]string
}

func NewCoverGovernance(store CoverStore, now Clock) *CoverGovernance {
	return &CoverGovernance{store: store, now: now, repairs: map[string]string{}}
}

func (g *CoverGovernance) Publish(ctx context.Context, category, scene string, asset domain.Asset, expected uint64) (domain.CoverSlot, error) {
	slot, err := g.store.GetSlot(ctx, category, scene)
	if err != nil {
		return slot, err
	}
	if err = slot.Publish(asset, expected, g.now()); err != nil {
		return slot, err
	}
	return slot, g.store.SaveSlot(ctx, slot)
}

func (g *CoverGovernance) BatchRepair(ctx context.Context, key, digest string, work func() error) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if err := work(); err != nil {
		return err
	}
	if prior, ok := g.repairs[key]; ok {
		if prior != digest {
			return ErrIdempotencyConflict
		}
		return nil
	}
	g.repairs[key] = digest
	return nil
}
