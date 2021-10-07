package flow

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"rent/kit/events"
	"rent/kit/logx"
	"rent/kit/testkit"
	"rent/kit/web"
	"rent/svc/directory"
	"rent/svc/edge"
	"rent/svc/leasing"
	"rent/svc/notify"
	"rent/svc/upkeep"
)

type harness struct {
	t                      *testing.T
	ctx                    context.Context
	edge                   http.Handler
	startDirectoryConsumer func()
}

func serve(t *testing.T, name string, routes func(r chi.Router)) *httptest.Server {
	t.Helper()
	router := web.NewRouter(web.Options{Service: name, Log: logx.Nop(), Reg: web.NewRegistry()})
	routes(router)
	srv := httptest.NewServer(router)
	t.Cleanup(srv.Close)
	return srv
}

func run(ctx context.Context, f func(context.Context) error) {
	go func() { _ = f(ctx) }()
}

func newHarness(t *testing.T, lateDirectory bool) *harness {
	t.Helper()
	bus := testkit.Bus(t)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	log := logx.Nop()

	dirDB := testkit.DB(t, events.Migrations(), directory.Migrations())
	dirSvc := directory.NewService(dirDB)
	dirSrv := serve(t, "directory", directory.NewAPI(dirSvc).Routes)
	client := directory.NewClient(dirSrv.URL)

	leaseDB := testkit.DB(t, events.Migrations(), leasing.Migrations())
	leaseSvc := leasing.NewService(leaseDB, client)
	leaseSrv := serve(t, "leasing", leasing.NewAPI(leaseSvc).Routes)

	upDB := testkit.DB(t, events.Migrations(), upkeep.Migrations())
	upSvc := upkeep.NewService(upDB, client)
	upSrv := serve(t, "upkeep", upkeep.NewAPI(upSvc).Routes)

	noteDB := testkit.DB(t, events.Migrations(), notify.Migrations())
	noteSvc := notify.NewService(noteDB)
	noteSrv := serve(t, "notify", notify.NewAPI(noteSvc).Routes)

	run(ctx, (&events.Consumer{DB: leaseDB, Bus: bus, Name: "leasing", Log: log, Handlers: leaseSvc.Handlers()}).Run)
	run(ctx, (&events.Consumer{DB: upDB, Bus: bus, Name: "upkeep", Log: log, Handlers: upSvc.Handlers()}).Run)
	run(ctx, (&events.Consumer{DB: noteDB, Bus: bus, Name: "notify", Log: log, Handlers: noteSvc.Handlers()}).Run)
	start := func() {
		run(ctx, (&events.Consumer{DB: dirDB, Bus: bus, Name: "directory", Log: log, Handlers: dirSvc.Handlers()}).Run)
	}
	if !lateDirectory {
		start()
	}
	for _, db := range []*events.Relay{
		{DB: dirDB, Pub: bus, Log: log, Every: 30 * time.Millisecond},
		{DB: leaseDB, Pub: bus, Log: log, Every: 30 * time.Millisecond},
		{DB: upDB, Pub: bus, Log: log, Every: 30 * time.Millisecond},
	} {
		run(ctx, db.Run)
	}
	time.Sleep(300 * time.Millisecond)

	page := t.TempDir()
	if err := os.WriteFile(page+"/index.html", []byte("<h1>Rent</h1>"), 0o644); err != nil {
		t.Fatal(err)
	}
	e, err := edge.New(edge.Config{
		Directory: dirSrv.URL, Leasing: leaseSrv.URL, Upkeep: upSrv.URL, Notify: noteSrv.URL,
		PageDir: page, Rate: 1000, Burst: 1000,
	}, log, web.NewRegistry())
	if err != nil {
		t.Fatal(err)
	}
	return &harness{t: t, ctx: ctx, edge: e.Handler(), startDirectoryConsumer: start}
}

func (h *harness) do(method, path string, body interface{}) (int, map[string]interface{}) {
	h.t.Helper()
	var reader *bytes.Reader
	if body != nil {
		raw, _ := json.Marshal(body)
		reader = bytes.NewReader(raw)
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, reader)
	rec := httptest.NewRecorder()
	h.edge.ServeHTTP(rec, req)
	out := map[string]interface{}{}
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func (h *harness) ok(method, path string, body interface{}) map[string]interface{} {
	h.t.Helper()
	code, out := h.do(method, path, body)
	if code >= 300 {
		h.t.Fatalf("%s %s -> %d %v", method, path, code, out)
	}
	return out
}

func (h *harness) eventually(what string, check func() bool) {
	h.t.Helper()
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		if check() {
			return
		}
		time.Sleep(40 * time.Millisecond)
	}
	h.t.Fatal("timed out waiting for: " + what)
}

func (h *harness) listing(id string) map[string]interface{} {
	h.t.Helper()
	code, out := h.do("GET", "/api/listings?city=Limassol", nil)
	if code != 200 {
		h.t.Fatal(code, out)
	}
	for _, item := range out["listings"].([]interface{}) {
		row := item.(map[string]interface{})
		if row["id"] == id {
			return row
		}
	}
	h.t.Fatal("listing not found", id)
	return nil
}

func (h *harness) texts(person string) string {
	h.t.Helper()
	_, out := h.do("GET", "/api/notifications?person="+person, nil)
	var all []string
	if rows, ok := out["notifications"].([]interface{}); ok {
		for _, row := range rows {
			all = append(all, row.(map[string]interface{})["text"].(string))
		}
	}
	return strings.Join(all, " | ")
}

func (h *harness) errorOf(method, path string, body interface{}) (int, string) {
	h.t.Helper()
	code, out := h.do(method, path, body)
	msg, _ := out["error"].(string)
	return code, msg
}

type people struct {
	ada, bob, cy string
	listing      string
}

func (h *harness) seed() people {
	h.t.Helper()
	p := people{
		ada: h.ok("POST", "/api/landlords", map[string]string{"name": "Ada"})["id"].(string),
		bob: h.ok("POST", "/api/tenants", map[string]string{"name": "Bob"})["id"].(string),
		cy:  h.ok("POST", "/api/tenants", map[string]string{"name": "Cy"})["id"].(string),
	}
	p.listing = h.ok("POST", "/api/listings", map[string]interface{}{
		"landlordId": p.ada, "title": "Sea view", "city": "Limassol", "street": "Germasogeia", "kind": "Flat",
		"rooms": 2, "floor": 2, "rent": 900, "furnished": true, "about": "Two rooms and a balcony",
	})["id"].(string)
	return p
}

func TestWholeRentalStory(t *testing.T) {
	h := newHarness(t, false)
	p := h.seed()

	board := h.ok("GET", "/api/board", nil)["cities"].([]interface{})
	if board[1].(map[string]interface{})["listings"].(float64) != 1 {
		t.Fatal("one free listing in Limassol", board)
	}

	bobReq := h.ok("POST", "/api/requests", map[string]string{"tenantId": p.bob, "listingId": p.listing, "note": "from September", "moveIn": "September"})
	cyReq := h.ok("POST", "/api/requests", map[string]string{"tenantId": p.cy, "listingId": p.listing, "note": "", "moveIn": "October"})
	if code, msg := h.errorOf("POST", "/api/requests", map[string]string{"tenantId": p.bob, "listingId": p.listing, "moveIn": "October"}); code != 409 || msg != "already asked" {
		t.Fatal(code, msg)
	}
	h.eventually("landlord hears about both requests", func() bool {
		text := h.texts(p.ada)
		return strings.Contains(text, "New request from Bob for Sea view") && strings.Contains(text, "New request from Cy for Sea view")
	})

	h.ok("POST", "/api/requests/decide", map[string]interface{}{"requestId": bobReq["id"], "landlordId": p.ada, "accept": true})
	h.eventually("listing becomes taken in the directory", func() bool { return h.listing(p.listing)["taken"] == true })
	board = h.ok("GET", "/api/board", nil)["cities"].([]interface{})
	if board[1].(map[string]interface{})["listings"].(float64) != 0 {
		t.Fatal("the board follows the taken flag", board)
	}
	cyRequests := h.ok("GET", "/api/requests?tenant="+p.cy, nil)["requests"].([]interface{})
	if cyRequests[0].(map[string]interface{})["id"] != cyReq["id"] || cyRequests[0].(map[string]interface{})["status"] != "declined" {
		t.Fatal(cyRequests)
	}
	h.eventually("tenants hear the decision", func() bool {
		return strings.Contains(h.texts(p.bob), "Your request for Sea view was accepted") &&
			strings.Contains(h.texts(p.cy), "Your request for Sea view was declined")
	})
	if code, msg := h.errorOf("POST", "/api/viewings", map[string]string{"listingId": p.listing, "tenantId": p.cy, "day": "Monday", "slot": "10"}); code != 409 || msg != "taken" {
		t.Fatal("viewings of a taken flat are closed", code, msg)
	}
	if code, msg := h.errorOf("POST", "/api/prices", map[string]interface{}{"listingId": p.listing, "landlordId": p.ada, "rent": 800}); code != 409 || msg != "taken" {
		t.Fatal(code, msg)
	}

	lease := h.ok("POST", "/api/leases", map[string]interface{}{"requestId": bobReq["id"], "landlordId": p.ada, "months": 6, "deposit": 1})
	bill := h.ok("POST", "/api/bills", map[string]string{"leaseId": lease["id"].(string), "landlordId": p.ada, "month": "September"})
	h.ok("POST", "/api/bills/pay", map[string]string{"billId": bill["id"].(string), "tenantId": p.bob})

	var repair map[string]interface{}
	h.eventually("tenant may ask for a repair once the hold arrives", func() bool {
		code, out := h.do("POST", "/api/repairs", map[string]string{"listingId": p.listing, "tenantId": p.bob, "title": "Tap", "detail": "leaks in the kitchen"})
		repair = out
		return code == http.StatusCreated
	})
	statement := h.ok("GET", "/api/statement?landlord="+p.ada, nil)
	if statement["collected"].(float64) != 900 || statement["deposit"].(float64) != 900 || statement["leases"].(float64) != 1 || statement["repairs"].(float64) != 1 || statement["unpaid"].(float64) != 0 {
		t.Fatal(statement)
	}

	h.ok("POST", "/api/leases/notice", map[string]string{"leaseId": lease["id"].(string), "tenantId": p.bob})
	h.eventually("a repair that is still open blocks moving out", func() bool {
		_, msg := h.errorOf("POST", "/api/leases/end", map[string]string{"leaseId": lease["id"].(string), "landlordId": p.ada})
		return msg == "open repair"
	})
	h.ok("POST", "/api/repairs/fix", map[string]string{"id": repair["id"].(string), "landlordId": p.ada})
	h.eventually("the fixed repair stops blocking", func() bool {
		_, msg := h.errorOf("POST", "/api/leases/end", map[string]string{"leaseId": lease["id"].(string), "landlordId": p.ada})
		return msg == "no keys"
	})
	h.ok("POST", "/api/checks", map[string]interface{}{"leaseId": lease["id"], "landlordId": p.ada, "note": "all fine", "ok": true})
	h.ok("POST", "/api/keys", map[string]string{"leaseId": lease["id"].(string), "landlordId": p.ada})
	ended := h.ok("POST", "/api/leases/end", map[string]string{"leaseId": lease["id"].(string), "landlordId": p.ada})
	if ended["status"] != "ended" {
		t.Fatal(ended)
	}

	h.eventually("the flat is free again", func() bool { return h.listing(p.listing)["taken"] == false })
	h.ok("POST", "/api/requests", map[string]string{"tenantId": p.cy, "listingId": p.listing, "note": "next year", "moveIn": "January"})
	h.eventually("everyone is told about the whole story", func() bool {
		ada, bob := h.texts(p.ada), h.texts(p.bob)
		return strings.Contains(ada, "The tenant gave notice for Sea view") && strings.Contains(ada, "Repair asked: Tap") &&
			strings.Contains(ada, "September was paid for Sea view") && strings.Contains(ada, "The lease for Sea view has ended") &&
			strings.Contains(bob, "New bill for September: 900 EUR for Sea view") && strings.Contains(bob, "Repair done: Tap") &&
			strings.Contains(bob, "keys are handed over")
	})

	code, _ := h.do("GET", "/metrics", nil)
	if code != 200 {
		t.Fatal("metrics", code)
	}
}

func TestEventsWaitForALateConsumer(t *testing.T) {
	h := newHarness(t, true)
	p := h.seed()
	req := h.ok("POST", "/api/requests", map[string]string{"tenantId": p.bob, "listingId": p.listing, "note": "", "moveIn": "September"})
	h.ok("POST", "/api/requests/decide", map[string]interface{}{"requestId": req["id"], "landlordId": p.ada, "accept": true})

	time.Sleep(600 * time.Millisecond)
	if h.listing(p.listing)["taken"] != false {
		t.Fatal("the directory has not heard anything yet")
	}
	if code, msg := h.errorOf("POST", "/api/requests", map[string]string{"tenantId": p.cy, "listingId": p.listing, "moveIn": "October"}); code != 409 || msg != "taken" {
		t.Fatal("the leasing service stays the source of truth", code, msg)
	}

	h.startDirectoryConsumer()
	h.eventually("the directory catches up", func() bool { return h.listing(p.listing)["taken"] == true })
}
