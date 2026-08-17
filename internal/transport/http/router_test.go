package http

import (
	"github.com/wyw14/cry036/internal/application"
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
