package http

import (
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

func TestWithdrawRejectsExpiredTopCandidateRegression(t *testing.T) {
	now := time.Date(2026, 8, 17, 12, 0, 0, 0, time.UTC)
	expired := now.Add(-time.Second)
	slot := domain.CoverSlot{CategoryID: "case", Scene: "mobile", ActiveAssetID: "broken", Version: 7}
	candidates := []domain.Candidate{{Asset: domain.Asset{ID: "expired-high", ExpiresAt: &expired, AllowedScenes: map[string]bool{"mobile": true}}, Approved: true, Rank: 100}, {Asset: domain.Asset{ID: "live-lower", AllowedScenes: map[string]bool{"mobile": true}}, Approved: true, Rank: 20}}
	if err := slot.Withdraw(candidates, domain.Asset{ID: "placeholder", AllowedScenes: map[string]bool{"mobile": true}}, 7, now); err != nil {
		t.Fatal(err)
	}
	if slot.ActiveAssetID != "live-lower" {
		t.Fatalf("expired candidate selected: %s", slot.ActiveAssetID)
	}
}
