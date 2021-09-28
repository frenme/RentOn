package web

import (
	"context"
	"net/http"
	"sort"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rs/zerolog"
)

type Check struct {
	Name string
	Fn   func(ctx context.Context) error
}

type Options struct {
	Service string
	Log     zerolog.Logger
	Reg     *prometheus.Registry
	Checks  []Check
	Extra   []func(http.Handler) http.Handler
}

func NewRegistry() *prometheus.Registry {
	reg := prometheus.NewRegistry()
	reg.MustRegister(prometheus.NewGoCollector(), prometheus.NewProcessCollector(prometheus.ProcessCollectorOpts{}))
	return reg
}

func NewRouter(opts Options) *chi.Mux {
	router := chi.NewRouter()
	router.Use(RequestIDs, Recover(opts.Log), AccessLog(opts.Log), NewMetrics(opts.Reg, opts.Service).Middleware)
	router.Use(opts.Extra...)
	router.NotFound(func(w http.ResponseWriter, r *http.Request) {
		JSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
	})
	router.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		JSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "bad method"})
	})
	router.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	router.Get("/readyz", ready(opts.Checks))
	router.Method(http.MethodGet, "/metrics", promhttp.HandlerFor(opts.Reg, promhttp.HandlerOpts{}))
	return router
}

func ready(checks []Check) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		var mu sync.Mutex
		var wg sync.WaitGroup
		failed := []string{}
		for _, check := range checks {
			wg.Add(1)
			go func(check Check) {
				defer wg.Done()
				if err := check.Fn(ctx); err != nil {
					mu.Lock()
					failed = append(failed, check.Name)
					mu.Unlock()
				}
			}(check)
		}
		wg.Wait()
		if len(failed) > 0 {
			sort.Strings(failed)
			JSON(w, http.StatusServiceUnavailable, map[string]interface{}{"status": "unready", "failed": failed})
			return
		}
		JSON(w, http.StatusOK, map[string]string{"status": "ready"})
	}
}
