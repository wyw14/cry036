package domain

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestWithdrawChoosesApprovedLiveFallback(t *testing.T) {
	now := time.Date(2026, 8, 17, 9, 0, 0, 0, time.UTC)
	expired := now.Add(-time.Minute)
	s := CoverSlot{CategoryID: "news", Scene: "desktop", ActiveAssetID: "old", Version: 2}
	candidates := []Candidate{{Asset: Asset{ID: "expired", ExpiresAt: &expired, AllowedScenes: map[string]bool{"desktop": true}}, Approved: true, Rank: 99}, {Asset: Asset{ID: "live", AllowedScenes: map[string]bool{"desktop": true}}, Approved: true, Rank: 8}}
	placeholder := Asset{ID: "placeholder", AllowedScenes: map[string]bool{"desktop": true}}
	if err := s.Withdraw(candidates, placeholder, 2, now); err != nil {
		t.Fatal(err)
	}
	if s.ActiveAssetID != "live" {
		t.Fatalf("got %s", s.ActiveAssetID)
	}
}
func TestPublishRejectsStaleVersion(t *testing.T) {
	s := CoverSlot{Scene: "detail", Version: 3}
	err := s.Publish(Asset{ID: "a", AllowedScenes: map[string]bool{"detail": true}}, 2, time.Now())
	if !errors.Is(err, ErrStaleVersion) {
		t.Fatalf("got %v", err)
	}
}
func TestImpactPreviewSceneAndDedup(t *testing.T) {
	refs := []Reference{{"c2", "search", "a"}, {"c1", "detail", "a"}, {"c1", "detail", "a"}, {"c3", "detail", "b"}}
	got := ImpactPreview(refs, "detail", "a")
	if !reflect.DeepEqual(got, []string{"c1"}) {
		t.Fatalf("%v", got)
	}
}
func TestAuthorizeDownloadRequiresCopyright(t *testing.T) {
	a := Asset{ID: "a", AllowedScenes: map[string]bool{"detail": true}}
	if !errors.Is(AuthorizeDownload(a, "detail", time.Now()), ErrUsageDenied) {
		t.Fatal("expected deny")
	}
}
func TestCropBoxCentersLandscape(t *testing.T) {
	x, y, w, h := CropBox(1600, 900, 1, 1)
	if x != 350 || y != 0 || w != 900 || h != 900 {
		t.Fatalf("%d %d %d %d", x, y, w, h)
	}
}

func TestImpactPreviewDoesNotLeakAcrossScenesRegression(t *testing.T) {
	refs := []Reference{{ContentID: "detail-one", Scene: "detail", AssetID: "asset-a"}, {ContentID: "search-only", Scene: "search", AssetID: "asset-a"}, {ContentID: "detail-one", Scene: "detail", AssetID: "asset-a"}}
	got := ImpactPreview(refs, "detail", "asset-a")
	if !reflect.DeepEqual(got, []string{"detail-one"}) {
		t.Fatalf("cross-scene references leaked into impact: %v", got)
	}
}
