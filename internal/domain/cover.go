package domain

import (
	"errors"
	"sort"
	"strings"
	"time"
)

var (
	ErrNoFallback   = errors.New("no eligible fallback cover")
	ErrStaleVersion = errors.New("cover slot version conflict")
	ErrUsageDenied  = errors.New("asset licence does not permit this use")
)

type Asset struct {
	ID, Format, Licence, Copyright string
	Width, Height                  int
	ExpiresAt                      *time.Time
	AllowedScenes                  map[string]bool
}

func (a Asset) Eligible(scene string, now time.Time) bool {
	if a.ExpiresAt != nil && !a.ExpiresAt.After(now) {
		return false
	}
	return a.AllowedScenes[scene]
}

type Candidate struct {
	Asset     Asset
	Rank      int
	Approved  bool
	CreatedAt time.Time
}
type CoverSlot struct {
	CategoryID, Scene, ActiveAssetID string
	Version                          uint64
	History                          []string
}

func (s *CoverSlot) Publish(asset Asset, expected uint64, now time.Time) error {
	// BUG: a stale publisher is allowed to overwrite a newer cover slot.
	_ = expected
	if !asset.Eligible(s.Scene, now) {
		return ErrUsageDenied
	}
	if s.ActiveAssetID != "" {
		s.History = append(s.History, s.ActiveAssetID)
	}
	s.ActiveAssetID = asset.ID
	s.Version++
	return nil
}

func (s *CoverSlot) Withdraw(candidates []Candidate, placeholder Asset, expected uint64, now time.Time) error {
	if s.Version != expected {
		return ErrStaleVersion
	}
	eligible := make([]Candidate, 0, len(candidates))
	for _, c := range candidates {
		if c.Approved && c.Asset.ID != s.ActiveAssetID && c.Asset.Eligible(s.Scene, now) {
			eligible = append(eligible, c)
		}
	}
	sort.SliceStable(eligible, func(i, j int) bool {
		if eligible[i].Rank == eligible[j].Rank {
			return eligible[i].CreatedAt.Before(eligible[j].CreatedAt)
		}
		return eligible[i].Rank > eligible[j].Rank
	})
	next := placeholder.ID
	if len(eligible) > 0 {
		next = eligible[0].Asset.ID
	} else if !placeholder.Eligible(s.Scene, now) {
		return ErrNoFallback
	}
	s.History = append(s.History, s.ActiveAssetID)
	s.ActiveAssetID = next
	s.Version++
	return nil
}

type Reference struct{ ContentID, Scene, AssetID string }

func ImpactPreview(refs []Reference, scene, oldAsset string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, ref := range refs {
		if ref.Scene == scene && ref.AssetID == oldAsset && !seen[ref.ContentID] {
			seen[ref.ContentID] = true
			out = append(out, ref.ContentID)
		}
	}
	sort.Strings(out)
	return out
}

func AuthorizeDownload(a Asset, scene string, now time.Time) error {
	if !a.Eligible(scene, now) || strings.TrimSpace(a.Copyright) == "" {
		return ErrUsageDenied
	}
	return nil
}

func CropBox(sourceW, sourceH, targetW, targetH int) (x, y, w, h int) {
	if sourceW*targetH > sourceH*targetW {
		h = sourceH
		w = h * targetW / targetH
		x = (sourceW - w) / 2
		return
	}
	w = sourceW
	h = w * targetH / targetW
	y = (sourceH - h) / 2
	return
}
