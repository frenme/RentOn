package edge

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/rs/zerolog"

	"rent/kit/rpc"
	"rent/kit/web"
)

type Config struct {
	Directory string
	Leasing   string
	Upkeep    string
	Notify    string
	PageDir   string
	Rate      float64
	Burst     int
}

type Edge struct {
	cfg     Config
	log     zerolog.Logger
	reg     *prometheus.Registry
	proxies map[string]http.Handler
	leasing *rpc.Client
	upkeep  *rpc.Client
	probe   *http.Client
}

var routes = []struct {
	upstream string
	prefixes []string
}{
	{"directory", []string{"/api/cities", "/api/board", "/api/landlords", "/api/tenants", "/api/listings", "/api/readings", "/api/prices"}},
	{"leasing", []string{"/api/requests", "/api/leases", "/api/bills", "/api/checks", "/api/keys"}},
	{"upkeep", []string{"/api/repairs", "/api/viewings"}},
	{"notify", []string{"/api/notifications"}},
}

func New(cfg Config, log zerolog.Logger, reg *prometheus.Registry) (*Edge, error) {
	urls := map[string]string{"directory": cfg.Directory, "leasing": cfg.Leasing, "upkeep": cfg.Upkeep, "notify": cfg.Notify}
	e := &Edge{cfg: cfg, log: log, reg: reg, proxies: map[string]http.Handler{}, probe: &http.Client{Timeout: 1500 * time.Millisecond}}
	for name, raw := range urls {
		target, err := url.Parse(raw)
		if err != nil || target.Scheme == "" || target.Host == "" {
			return nil, fmt.Errorf("bad %s url %q", name, raw)
		}
		e.proxies[name] = e.proxy(target)
	}
	e.leasing = rpc.New("leasing", cfg.Leasing, 5*time.Second)
	e.upkeep = rpc.New("upkeep", cfg.Upkeep, 5*time.Second)
	return e, nil
}

func (e *Edge) proxy(target *url.URL) http.Handler {
	transport := &http.Transport{
		DialContext:           (&net.Dialer{Timeout: 3 * time.Second}).DialContext,
		ResponseHeaderTimeout: 10 * time.Second,
		MaxIdleConnsPerHost:   32,
		IdleConnTimeout:       60 * time.Second,
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	director := proxy.Director
	proxy.Director = func(req *http.Request) {
		req.Header.Del("X-Forwarded-For")
		director(req)
		req.Header.Set("X-Request-Id", web.RequestID(req.Context()))
		req.Host = target.Host
	}
	proxy.Transport = transport
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		e.log.Warn().Err(err).Str("request_id", web.RequestID(r.Context())).Str("upstream", target.Host).Msg("proxy")
		var netErr net.Error
		status := http.StatusBadGateway
		if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &netErr) && netErr.Timeout()) {
			status = http.StatusGatewayTimeout
		}
		web.JSON(w, status, map[string]string{"error": "service is not answering"})
	}
	return proxy
}

func (e *Edge) Handler() http.Handler {
	router := web.NewRouter(web.Options{
		Service: "edge", Log: e.log, Reg: e.reg,
		Checks: e.checks(),
		Extra:  []func(http.Handler) http.Handler{web.Secure, web.NewLimiter(e.cfg.Rate, e.cfg.Burst).Middleware},
	})
	for _, route := range routes {
		proxy := e.proxies[route.upstream]
		for _, prefix := range route.prefixes {
			router.Handle(prefix, proxy)
			router.Handle(prefix+"/*", proxy)
		}
	}
	router.Get("/api/statement", web.H(e.statement))
	router.HandleFunc("/api/*", func(w http.ResponseWriter, r *http.Request) {
		web.JSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
	})
	router.HandleFunc("/internal/*", func(w http.ResponseWriter, r *http.Request) {
		web.JSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
	})
	router.Handle("/*", http.FileServer(http.Dir(e.cfg.PageDir)))
	return router
}

func (e *Edge) checks() []web.Check {
	targets := map[string]string{"directory": e.cfg.Directory, "leasing": e.cfg.Leasing, "upkeep": e.cfg.Upkeep, "notify": e.cfg.Notify}
	var checks []web.Check
	for name, base := range targets {
		base := base
		checks = append(checks, web.Check{Name: name, Fn: func(ctx context.Context) error {
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/readyz", nil)
			if err != nil {
				return err
			}
			res, err := e.probe.Do(req)
			if err != nil {
				return err
			}
			defer res.Body.Close()
			if res.StatusCode != http.StatusOK {
				return fmt.Errorf("status %d", res.StatusCode)
			}
			return nil
		}})
	}
	return checks
}

type statement struct {
	Collected int `json:"collected"`
	Deposit   int `json:"deposit"`
	Unpaid    int `json:"unpaid"`
	Leases    int `json:"leases"`
	Repairs   int `json:"repairs"`
	Viewings  int `json:"viewings"`
}

func (e *Edge) statement(w http.ResponseWriter, r *http.Request) error {
	query := url.Values{"landlord": {r.URL.Query().Get("landlord")}}
	var money struct {
		Collected int `json:"collected"`
		Deposit   int `json:"deposit"`
		Unpaid    int `json:"unpaid"`
		Leases    int `json:"leases"`
	}
	var work struct {
		Repairs  int `json:"repairs"`
		Viewings int `json:"viewings"`
	}
	workDone := make(chan error, 1)
	go func() {
		workDone <- e.upkeep.Get(r.Context(), "/internal/counts", query, &work)
	}()
	moneyErr := e.leasing.Get(r.Context(), "/internal/statement", query, &money)
	workErr := <-workDone
	if moneyErr != nil {
		return moneyErr
	}
	if workErr != nil {
		return workErr
	}
	web.JSON(w, http.StatusOK, statement{
		Collected: money.Collected, Deposit: money.Deposit, Unpaid: money.Unpaid, Leases: money.Leases,
		Repairs: work.Repairs, Viewings: work.Viewings,
	})
	return nil
}
