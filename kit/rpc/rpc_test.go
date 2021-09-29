package rpc

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"rent/kit/fail"
	"rent/kit/web"
)

func TestBreakerOpensAndRecovers(t *testing.T) {
	now := time.Unix(1000, 0)
	b := NewBreaker(3, 10*time.Second)
	b.now = func() time.Time { return now }
	for i := 0; i < 3; i++ {
		if !b.Allow() {
			t.Fatal("should be closed")
		}
		b.Failure()
	}
	if b.Allow() {
		t.Fatal("should be open")
	}
	now = now.Add(11 * time.Second)
	if !b.Allow() {
		t.Fatal("probe expected")
	}
	if b.Allow() {
		t.Fatal("only one probe")
	}
	b.Failure()
	if b.Allow() {
		t.Fatal("failed probe reopens")
	}
	now = now.Add(11 * time.Second)
	if !b.Allow() {
		t.Fatal("second probe")
	}
	b.Success()
	if !b.Allow() || b.Open() {
		t.Fatal("should be closed again")
	}
}

func TestGetRetriesServerErrors(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&calls, 1) < 3 {
			http.Error(w, "boom", http.StatusBadGateway)
			return
		}
		web.JSON(w, http.StatusOK, map[string]string{"name": "Ada"})
	}))
	defer srv.Close()
	client := New("dir", srv.URL, time.Second)
	var out struct{ Name string }
	if err := client.Get(context.Background(), "/x", nil, &out); err != nil || out.Name != "Ada" {
		t.Fatal(out, err)
	}
	if atomic.LoadInt32(&calls) != 3 {
		t.Fatal("calls", calls)
	}
}

func TestGetPassesBusinessErrors(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		web.JSON(w, http.StatusNotFound, map[string]string{"error": "missing tenant"})
	}))
	defer srv.Close()
	client := New("dir", srv.URL, time.Second)
	err := client.Get(context.Background(), "/x", nil, nil)
	if !fail.Has(err, fail.KindMissing) || err.Error() != "missing tenant" {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatal("business errors are not retried")
	}
}

func TestRequestIDTravels(t *testing.T) {
	var seen string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = r.Header.Get("X-Request-Id")
		web.JSON(w, http.StatusOK, map[string]string{})
	}))
	defer srv.Close()
	client := New("dir", srv.URL, time.Second)
	ctx := web.WithRequestID(context.Background(), "rq-123")
	if err := client.Get(ctx, "/x", nil, nil); err != nil || seen != "rq-123" {
		t.Fatal(seen, err)
	}
}

func TestDownServiceTripsBreaker(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close()
	client := New("dir", url, 200*time.Millisecond)
	for i := 0; i < 3; i++ {
		err := client.Get(context.Background(), "/x", nil, nil)
		if !fail.Has(err, fail.KindUnavailable) {
			t.Fatal(err)
		}
	}
	if !client.breaker.Open() {
		t.Fatal("breaker should be open")
	}
}
