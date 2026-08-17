package application

import (
	"context"
	"errors"
	"github.com/wyw14/cry036/internal/repository"
	"testing"
)

func TestBatchRepairIsIdempotent(t *testing.T) {
	g := NewCoverGovernance(repository.NewMemoryCoverStore(), nil)
	calls := 0
	work := func() error { calls++; return nil }
	if err := g.BatchRepair(context.Background(), "k", "d", work); err != nil {
		t.Fatal(err)
	}
	if err := g.BatchRepair(context.Background(), "k", "d", work); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("calls=%d", calls)
	}
	if !errors.Is(g.BatchRepair(context.Background(), "k", "other", work), ErrIdempotencyConflict) {
		t.Fatal("expected conflict")
	}
}

func TestBatchRepairRetryDoesNotReplayWorkRegression(t *testing.T) {
	app := NewCoverGovernance(repository.NewMemoryCoverStore(), nil)
	writes := 0
	work := func() error { writes++; return nil }
	if err := app.BatchRepair(context.Background(), "repair-44", "same-payload", work); err != nil {
		t.Fatal(err)
	}
	if err := app.BatchRepair(context.Background(), "repair-44", "same-payload", work); err != nil {
		t.Fatal(err)
	}
	if writes != 1 {
		t.Fatalf("idempotent retry replayed mutations: writes=%d", writes)
	}
}
