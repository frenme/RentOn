package web

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"rent/kit/fail"
	"rent/kit/logx"
)

func newRouter(checks ...Check) http.Handler {
	router := NewRouter(Options{Service: "test", Log: logx.Nop(), Reg: NewRegistry(), Checks: checks})
	router.Get("/boom", func(w http.ResponseWriter, r *http.Request) { panic("boom") })
	router.Get("/missing", H(func(w http.ResponseWriter, r *http.Request) error { return fail.Missing("missing thing") }))
	router.Get("/denied", H(func(w http.ResponseWriter, r *http.Request) error { return fail.Denied("not yours") }))
	router.Get("/conflict", H(func(w http.ResponseWriter, r *http.Request) error { return fail.Conflict("taken") }))
	router.Get("/raw", H(func(w http.ResponseWriter, r *http.Request) error { return errors.New("db password is hunter2") }))
	router.Post("/echo", H(func(w http.ResponseWriter, r *http.Request) error {
		var body struct{ Name string }
		if err := Decode(w, r, &body); err != nil {
			return err
		}
		JSON(w, http.StatusOK, map[string]string{"name": body.Name, "id": RequestID(r.Context())})
		return nil
	}))
	return router
}

func get(h http.Handler, method, path, body string, headers ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestErrorsBecomeStatuses(t *testing.T) {
	h := newRouter()
	cases := map[string]int{"/missing": 404, "/denied": 403, "/conflict": 409, "/raw": 500, "/nope": 404}
	for path, want := range cases {
		if rec := get(h, "GET", path, ""); rec.Code != want {
			t.Fatalf("%s -> %d", path, rec.Code)
		}
	}
	if rec := get(h, "GET", "/raw", ""); strings.Contains(rec.Body.String(), "hunter2") {
		t.Fatal("internal errors must not leak", rec.Body)
	}
	if rec := get(h, "DELETE", "/missing", ""); rec.Code != 405 || !strings.Contains(rec.Body.String(), `"error":"bad method"`) {
		t.Fatal(rec.Code, rec.Body)
	}
}

func TestPanicBecomesJSON(t *testing.T) {
	rec := get(newRouter(), "GET", "/boom", "")
	if rec.Code != 500 || !strings.Contains(rec.Body.String(), `"error":"internal error"`) {
		t.Fatal(rec.Code, rec.Body)
	}
}

func TestRequestIDs(t *testing.T) {
	h := newRouter()
	rec := get(h, "POST", "/echo", `{"Name":"Ada"}`, "X-Request-Id", "rq-keep_1")
	if rec.Header().Get("X-Request-Id") != "rq-keep_1" || !strings.Contains(rec.Body.String(), `"id":"rq-keep_1"`) {
		t.Fatal(rec.Header(), rec.Body)
	}
	rec = get(h, "POST", "/echo", `{}`, "X-Request-Id", "bad id with spaces")
	if id := rec.Header().Get("X-Request-Id"); id == "" || strings.Contains(id, " ") {
		t.Fatal("a bad id is replaced", id)
	}
}

func TestDecodeRejectsBadBodies(t *testing.T) {
	h := newRouter()
	for _, body := range []string{``, `{`, `[]`, `{"Name":"a"} {"Name":"b"}`, `{"Name":1}`} {
		if rec := get(h, "POST", "/echo", body); rec.Code != 400 {
			t.Fatalf("%q -> %d", body, rec.Code)
		}
	}
	huge := `{"Name":"` + strings.Repeat("a", 70000) + `"}`
	if rec := get(h, "POST", "/echo", huge); rec.Code != 400 {
		t.Fatal("large bodies are cut", rec.Code)
	}
}

func TestHealthReadyAndMetrics(t *testing.T) {
	down := Check{Name: "database", Fn: func(ctx context.Context) error { return errors.New("down") }}
	up := Check{Name: "bus", Fn: func(ctx context.Context) error { return nil }}
	if rec := get(newRouter(up), "GET", "/readyz", ""); rec.Code != 200 {
		t.Fatal(rec.Code)
	}
	rec := get(newRouter(up, down), "GET", "/readyz", "")
	if rec.Code != 503 || !strings.Contains(rec.Body.String(), `"failed":["database"]`) {
		t.Fatal(rec.Code, rec.Body)
	}
	h := newRouter()
	if rec = get(h, "GET", "/healthz", ""); rec.Code != 200 {
		t.Fatal(rec.Code)
	}
	get(h, "GET", "/missing", "")
	metrics := get(h, "GET", "/metrics", "").Body.String()
	if !strings.Contains(metrics, `http_requests_total{method="GET",route="/missing",service="test",status="4xx"} 1`) {
		t.Fatal("route metrics expected", metrics)
	}
}

func TestLimiterRefills(t *testing.T) {
	now := time.Unix(100, 0)
	l := NewLimiter(2, 2)
	l.now = func() time.Time { return now }
	if !l.Allow("a") || !l.Allow("a") || l.Allow("a") {
		t.Fatal("burst of two")
	}
	if !l.Allow("b") {
		t.Fatal("clients are independent")
	}
	now = now.Add(600 * time.Millisecond)
	if !l.Allow("a") || l.Allow("a") {
		t.Fatal("one token after 0.5s")
	}
}

func TestLimiterSweepsIdleClients(t *testing.T) {
	now := time.Unix(100, 0)
	l := NewLimiter(1, 1)
	l.now = func() time.Time { return now }
	for i := 0; i < 10000; i++ {
		l.buckets[string(rune(i))+"x"] = &bucket{tokens: 1, seen: now.Add(-2 * time.Minute)}
	}
	l.Allow("fresh")
	if len(l.buckets) > 2 {
		t.Fatal("idle buckets must be swept", len(l.buckets))
	}
}

func TestSecureHeaders(t *testing.T) {
	rec := httptest.NewRecorder()
	Secure(http.NotFoundHandler()).ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Header().Get("X-Frame-Options") != "DENY" || rec.Header().Get("Referrer-Policy") != "same-origin" {
		t.Fatal(rec.Header())
	}
}
