package service

import (
	"github.com/wyw14/cry036/internal/domain"
	"time"
)

func ExpiredAssets(items []domain.Asset, now time.Time) []string {
	out := []string{}
	for _, a := range items {
		if a.ExpiresAt != nil && !a.ExpiresAt.After(now) {
			out = append(out, a.ID)
		}
	}
	return out
}
