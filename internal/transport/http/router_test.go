package http

import (
	"errors"
	"github.com/wyw14/cry036/internal/application"
	"github.com/wyw14/cry036/internal/domain"
	"github.com/wyw14/cry036/internal/repository"
	"go.uber.org/zap"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHealth(t *testing.T) {
	r := NewRouter(application.NewCoverGovernance(repository.NewMemoryCoverStore(), func() time.Time { return time.Unix(0, 0) }), zap.NewNop())
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	r.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
}

func TestStalePublishDoesNotMutateCoverSlotRegression(t *testing.T) {
	slot := domain.CoverSlot{CategoryID: "news", Scene: "detail", ActiveAssetID: "current", Version: 9}
	asset := domain.Asset{ID: "stale-write", Copyright: "internal", AllowedScenes: map[string]bool{"detail": true}}
	err := slot.Publish(asset, 8, time.Date(2026, 8, 17, 0, 0, 0, 0, time.UTC))
	if !errors.Is(err, domain.ErrStaleVersion) {
		t.Fatalf("want version conflict, got %v", err)
	}
	if slot.ActiveAssetID != "current" || slot.Version != 9 || len(slot.History) != 0 {
		t.Fatalf("stale publish mutated slot: %+v", slot)
	}
}
