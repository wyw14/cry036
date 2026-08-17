package main

import (
	"context"
	"errors"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/wyw14/cry036/internal/application"
	"github.com/wyw14/cry036/internal/config"
	"github.com/wyw14/cry036/internal/repository"
	coverhttp "github.com/wyw14/cry036/internal/transport/http"
	"go.uber.org/zap"
)

func main() {
	cfg := config.Load()
	log, _ := zap.NewProduction()
	defer log.Sync()
	store := repository.NewMemoryCoverStore()
	app := application.NewCoverGovernance(store, time.Now)
	srv := &http.Server{Addr: ":" + cfg.Port, Handler: coverhttp.NewRouter(app, log), ReadHeaderTimeout: 5 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("http server", zap.Error(err))
		}
	}()
	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdown)
}
