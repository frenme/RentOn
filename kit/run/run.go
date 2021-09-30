package run

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/rs/zerolog"

	"rent/kit/env"
	"rent/kit/logx"
	"rent/kit/web"
)

type App struct {
	Name string
	Log  zerolog.Logger
	Reg  *prometheus.Registry
	Addr string
}

func Main(name string, boot func(ctx context.Context, app *App) error) {
	log := logx.New(name)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	app := &App{Name: name, Log: log, Reg: web.NewRegistry(), Addr: env.Get("ADDR", ":8080")}
	err := boot(ctx, app)
	stop()
	if err != nil {
		log.Error().Err(err).Msg("stopped with an error")
		os.Exit(1)
	}
	log.Info().Msg("stopped")
}

func (a *App) Serve(ctx context.Context, h http.Handler, workers ...func(ctx context.Context) error) error {
	server := &http.Server{
		Addr:              a.Addr,
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	workCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	var wg sync.WaitGroup
	failed := make(chan error, len(workers)+1)
	for _, worker := range workers {
		wg.Add(1)
		go func(worker func(ctx context.Context) error) {
			defer wg.Done()
			if err := worker(workCtx); err != nil {
				failed <- err
			}
		}(worker)
	}
	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			failed <- err
		}
	}()
	a.Log.Info().Str("addr", a.Addr).Msg("listening")
	var result error
	select {
	case <-ctx.Done():
	case result = <-failed:
	}
	shutdown, stop := context.WithTimeout(context.Background(), 10*time.Second)
	defer stop()
	if err := server.Shutdown(shutdown); err != nil && result == nil {
		result = err
	}
	cancel()
	wg.Wait()
	return result
}
