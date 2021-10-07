package edge

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"rent/kit/logx"
	"rent/kit/web"
)

func upstream(t *testing.T, name string, extra func(mux *http.ServeMux)) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/readyz", func(w http.ResponseWriter, r *http.Request) {
		web.JSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		web.JSON(w, http.StatusOK, map[string]string{"service": name, "path": r.URL.Path, "query": r.URL.RawQuery, "request_id": r.Header.Get("X-Request-Id"), "forwarded": r.Header.Get("X-Forwarded-For")})
	})
	if extra != nil {
		extra(mux)
	}
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

type stack struct {
	handler http.Handler
	dir     string
}

func newStack(t *testing.T, rate float64, burst int, override map[string]func(mux *http.ServeMux)) *stack {
	t.Helper()
	page := t.TempDir()
	if err := os.WriteFile(filepath.Join(page, "index.html"), []byte("<h1>Rent</h1>"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := Config{
		Directory: upstream(t, "directory", override["directory"]).URL,
		Leasing:   upstream(t, "leasing", override["leasing"]).URL,
		Upkeep:    upstream(t, "upkeep", override["upkeep"]).URL,
		Notify:    upstream(t, "notify", override["notify"]).URL,
		PageDir:   page, Rate: rate, Burst: burst,
	}
	e, err := New(cfg, logx.Nop(), web.NewRegistry())
	if err != nil {
		t.Fatal(err)
	}
	return &stack{handler: e.Handler(), dir: page}
}

func (s *stack) call(method, path string) (int, string, http.Header) {
	req := httptest.NewRequest(method, path, nil)
	req.RemoteAddr = "10.1.1.1:5000"
	rec := httptest.NewRecorder()
	s.handler.ServeHTTP(rec, req)
	body, _ := io.ReadAll(rec.Body)
	return rec.Code, string(body), rec.Header()
}

func TestRoutesGoToTheRightService(t *testing.T) {
	s := newStack(t, 1000, 1000, nil)
	cases := map[string]string{
		"/api/cities":               "directory",
		"/api/board":                "directory",
		"/api/listings?city=Paphos": "directory",
		"/api/prices":               "directory",
		"/api/requests":             "leasing",
		"/api/requests/decide":      "leasing",
		"/api/leases/notice":        "leasing",
		"/api/bills/pay":            "leasing",
		"/api/keys":                 "leasing",
		"/api/repairs/fix":          "upkeep",
		"/api/viewings":             "upkeep",
		"/api/notifications":        "notify",
	}
	for path, want := range cases {
		code, body, head := s.call("GET", path)
		if code != 200 || !strings.Contains(body, `"service":"`+want+`"`) {
			t.Fatalf("%s -> %d %s", path, code, body)
		}
		if head.Get("X-Request-Id") == "" || !strings.Contains(body, `"request_id":"`+head.Get("X-Request-Id")+`"`) {
			t.Fatal("request id must reach the service", body, head)
		}
	}
	_, body, _ := s.call("GET", "/api/listings?city=Paphos")
	if !strings.Contains(body, `"query":"city=Paphos"`) {
		t.Fatal(body)
	}
}

func TestInternalAndUnknownRoutesAreClosed(t *testing.T) {
	s := newStack(t, 1000, 1000, nil)
	for _, path := range []string{"/internal/counts", "/internal/statement?landlord=x", "/internal/listings/ls_1", "/api/unknown", "/api/leasesx"} {
		code, body, _ := s.call("GET", path)
		if code != 404 || !strings.Contains(body, `"error":"not found"`) {
			t.Fatalf("%s -> %d %s", path, code, body)
		}
	}
}

func TestStaticPageAndHeaders(t *testing.T) {
	s := newStack(t, 1000, 1000, nil)
	code, body, head := s.call("GET", "/")
	if code != 200 || !strings.Contains(body, "<h1>Rent</h1>") {
		t.Fatal(code, body)
	}
	if head.Get("X-Frame-Options") != "DENY" || head.Get("X-Content-Type-Options") != "nosniff" || head.Get("Content-Security-Policy") == "" {
		t.Fatal(head)
	}
	if code, _, _ = s.call("GET", "/missing.js"); code != 404 {
		t.Fatal(code)
	}
}

func TestForwardedForCannotBeSpoofed(t *testing.T) {
	s := newStack(t, 1000, 1000, nil)
	req := httptest.NewRequest("GET", "/api/cities", nil)
	req.RemoteAddr = "10.1.1.1:5000"
	req.Header.Set("X-Forwarded-For", "6.6.6.6")
	rec := httptest.NewRecorder()
	s.handler.ServeHTTP(rec, req)
	if !strings.Contains(rec.Body.String(), `"forwarded":"10.1.1.1"`) {
		t.Fatal(rec.Body)
	}
}

func TestRateLimitPerClient(t *testing.T) {
	s := newStack(t, 0.001, 3, nil)
	for i := 0; i < 3; i++ {
		if code, _, _ := s.call("GET", "/api/cities"); code != 200 {
			t.Fatal("within burst", i, code)
		}
	}
	code, body, head := s.call("GET", "/api/cities")
	if code != http.StatusTooManyRequests || head.Get("Retry-After") == "" || !strings.Contains(body, "slow down") {
		t.Fatal(code, body)
	}
	if code, _, _ = s.call("GET", "/healthz"); code != 200 {
		t.Fatal("health checks are never limited", code)
	}
}

func TestStatementJoinsTwoServices(t *testing.T) {
	s := newStack(t, 1000, 1000, map[string]func(*http.ServeMux){
		"leasing": func(mux *http.ServeMux) {
			mux.HandleFunc("/internal/statement", func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Get("landlord") == "ld_none" {
					web.JSON(w, 404, map[string]string{"error": "missing landlord"})
					return
				}
				web.JSON(w, 200, map[string]int{"collected": 1800, "deposit": 900, "unpaid": 2, "leases": 1})
			})
		},
		"upkeep": func(mux *http.ServeMux) {
			mux.HandleFunc("/internal/counts", func(w http.ResponseWriter, r *http.Request) {
				web.JSON(w, 200, map[string]int{"repairs": 3, "viewings": 4})
			})
		},
	})
	code, body, _ := s.call("GET", "/api/statement?landlord=ld_ada")
	want := `{"collected":1800,"deposit":900,"unpaid":2,"leases":1,"repairs":3,"viewings":4}`
	if code != 200 || strings.TrimSpace(body) != want {
		t.Fatal(code, body)
	}
	code, body, _ = s.call("GET", "/api/statement?landlord=ld_none")
	if code != 404 || !strings.Contains(body, "missing landlord") {
		t.Fatal(code, body)
	}
}

func TestDownServiceGivesJSONBadGateway(t *testing.T) {
	s := newStack(t, 1000, 1000, nil)
	dead := httptest.NewServer(http.NotFoundHandler())
	url := dead.URL
	dead.Close()
	e, err := New(Config{Directory: url, Leasing: url, Upkeep: url, Notify: url, PageDir: s.dir, Rate: 100, Burst: 100}, logx.Nop(), web.NewRegistry())
	if err != nil {
		t.Fatal(err)
	}
	h := e.Handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/cities", nil))
	if rec.Code != http.StatusBadGateway || !strings.Contains(rec.Body.String(), `"error":"service is not answering"`) {
		t.Fatal(rec.Code, rec.Body)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/statement?landlord=x", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatal(rec.Code, rec.Body)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/readyz", nil))
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), `"failed":["directory","leasing","notify","upkeep"]`) {
		t.Fatal(rec.Code, rec.Body)
	}
}

func TestReadyWhenEveryServiceIsReady(t *testing.T) {
	s := newStack(t, 1000, 1000, nil)
	if code, body, _ := s.call("GET", "/readyz"); code != 200 || !strings.Contains(body, "ready") {
		t.Fatal(code, body)
	}
}

func TestBadConfig(t *testing.T) {
	if _, err := New(Config{Directory: "nope", Leasing: "http://a", Upkeep: "http://b", Notify: "http://c"}, logx.Nop(), web.NewRegistry()); err == nil {
		t.Fatal("bad url must be rejected")
	}
}
