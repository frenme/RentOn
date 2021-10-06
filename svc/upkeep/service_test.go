package upkeep

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"rent/contract"
	"rent/kit/events"
	"rent/kit/fail"
	"rent/kit/logx"
	"rent/kit/testkit"
	"rent/kit/web"
	"rent/svc/directory"
)

type fakeDir struct {
	mu       sync.Mutex
	tenants  map[string]bool
	landlord map[string]bool
	listings map[string]directory.Listing
}

func (f *fakeDir) Tenant(ctx context.Context, id string) (directory.Person, error) {
	if !f.tenants[id] {
		return directory.Person{}, fail.Missing("missing tenant")
	}
	return directory.Person{ID: id}, nil
}

func (f *fakeDir) Landlord(ctx context.Context, id string) (directory.Person, error) {
	if !f.landlord[id] {
		return directory.Person{}, fail.Missing("missing landlord")
	}
	return directory.Person{ID: id}, nil
}

func (f *fakeDir) Listing(ctx context.Context, id string) (directory.Listing, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	l, ok := f.listings[id]
	if !ok {
		return directory.Listing{}, fail.Missing("missing listing")
	}
	return l, nil
}

type world struct {
	svc *Service
	db  *sql.DB
	dir *fakeDir
	ctx context.Context
}

func newWorld(t *testing.T) *world {
	t.Helper()
	db := testkit.DB(t, events.Migrations(), Migrations())
	dir := &fakeDir{
		tenants:  map[string]bool{"tn_bob": true, "tn_cy": true},
		landlord: map[string]bool{"ld_ada": true, "ld_eve": true},
		listings: map[string]directory.Listing{
			"ls_1": {ID: "ls_1", LandlordID: "ld_ada", Title: "Sea view"},
		},
	}
	return &world{svc: NewService(db, dir), db: db, dir: dir, ctx: context.Background()}
}

func (w *world) hold(t *testing.T, name, tenant string, seq int64) {
	t.Helper()
	body, _ := json.Marshal(contract.Hold{ListingID: "ls_1", TenantID: tenant})
	tx, err := w.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if err = w.svc.Handlers()[name](w.ctx, tx, events.Event{ID: "ev", Seq: seq, Name: name, Data: body}); err != nil {
		t.Fatal(err)
	}
	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}
}

func wantErr(t *testing.T, err error, kind fail.Kind, msg string) {
	t.Helper()
	if !fail.Has(err, kind) || err.Error() != msg {
		t.Fatalf("want %q, got %v", msg, err)
	}
}

func TestRepairRules(t *testing.T) {
	w := newWorld(t)
	_, err := w.svc.AskRepair(w.ctx, "ls_1", "tn_bob", "", "leak")
	wantErr(t, err, fail.KindInvalid, "bad title")
	_, err = w.svc.AskRepair(w.ctx, "ls_1", "tn_bob", "Tap", "")
	wantErr(t, err, fail.KindInvalid, "bad detail")
	_, err = w.svc.AskRepair(w.ctx, "ls_1", "tn_nobody", "Tap", "leak")
	wantErr(t, err, fail.KindMissing, "missing tenant")
	_, err = w.svc.AskRepair(w.ctx, "ls_9", "tn_bob", "Tap", "leak")
	wantErr(t, err, fail.KindMissing, "missing listing")
	_, err = w.svc.AskRepair(w.ctx, "ls_1", "tn_bob", "Tap", "leak")
	wantErr(t, err, fail.KindDenied, "not yours")

	w.hold(t, contract.HoldPlaced, "tn_bob", 4)
	row, err := w.svc.AskRepair(w.ctx, "ls_1", "tn_bob", "Tap", "leaks in the kitchen")
	if err != nil || row.Status != "open" || row.LandlordID != "ld_ada" {
		t.Fatal(row, err)
	}
	_, err = w.svc.AskRepair(w.ctx, "ls_1", "tn_bob", "Window", "does not close")
	wantErr(t, err, fail.KindConflict, "already open")
	_, err = w.svc.AskRepair(w.ctx, "ls_1", "tn_cy", "Tap", "leak")
	wantErr(t, err, fail.KindDenied, "not yours")

	_, err = w.svc.FixRepair(w.ctx, "rp_none", "ld_ada")
	wantErr(t, err, fail.KindMissing, "missing repair")
	_, err = w.svc.FixRepair(w.ctx, row.ID, "ld_eve")
	wantErr(t, err, fail.KindDenied, "not yours")
	fixed, err := w.svc.FixRepair(w.ctx, row.ID, "ld_ada")
	if err != nil || fixed.Status != "fixed" {
		t.Fatal(fixed, err)
	}
	_, err = w.svc.FixRepair(w.ctx, row.ID, "ld_ada")
	wantErr(t, err, fail.KindConflict, "not open")
	if _, err = w.svc.AskRepair(w.ctx, "ls_1", "tn_bob", "Window", "does not close"); err != nil {
		t.Fatal("a fixed repair does not block a new one", err)
	}

	rows, err := w.svc.RepairsFor(w.ctx, "ld_ada")
	if err != nil || len(rows) != 2 || rows[0].Title != "Window" {
		t.Fatal(rows, err)
	}
	if _, err = w.svc.RepairsFor(w.ctx, "tn_bob"); !fail.Has(err, fail.KindMissing) {
		t.Fatal(err)
	}

	w.hold(t, contract.HoldReleased, "tn_bob", 9)
	_, err = w.svc.FixRepair(w.ctx, row.ID, "ld_ada")
	wantErr(t, err, fail.KindConflict, "not open")
	var names []string
	rs, _ := w.db.Query(`SELECT name FROM outbox ORDER BY id`)
	for rs.Next() {
		var n string
		rs.Scan(&n)
		names = append(names, n)
	}
	rs.Close()
	if strings.Join(names, ",") != "repair.opened,repair.fixed,repair.opened" {
		t.Fatal(names)
	}
}

func TestTenancyEventsAreOrdered(t *testing.T) {
	w := newWorld(t)
	w.hold(t, contract.HoldPlaced, "tn_bob", 7)
	w.hold(t, contract.HoldReleased, "tn_bob", 5)
	if _, err := w.svc.AskRepair(w.ctx, "ls_1", "tn_bob", "Tap", "leak"); err != nil {
		t.Fatal("an old release must not cancel a newer hold", err)
	}
	w.hold(t, contract.HoldReleased, "tn_bob", 11)
	if _, err := w.svc.AskRepair(w.ctx, "ls_1", "tn_bob", "Door", "stuck"); err == nil {
		t.Fatal("after the release the tenant has no flat")
	}
}

func TestViewingRules(t *testing.T) {
	w := newWorld(t)
	_, err := w.svc.AskViewing(w.ctx, "ls_1", "tn_bob", "Sunday", "10")
	wantErr(t, err, fail.KindInvalid, "bad day")
	_, err = w.svc.AskViewing(w.ctx, "ls_1", "tn_bob", "Monday", "11")
	wantErr(t, err, fail.KindInvalid, "bad slot")
	_, err = w.svc.AskViewing(w.ctx, "ls_1", "tn_nobody", "Monday", "10")
	wantErr(t, err, fail.KindMissing, "missing tenant")
	row, err := w.svc.AskViewing(w.ctx, "ls_1", "tn_bob", "Monday", "10")
	if err != nil || row.Status != "asked" || row.LandlordID != "ld_ada" {
		t.Fatal(row, err)
	}
	_, err = w.svc.AskViewing(w.ctx, "ls_1", "tn_bob", "Tuesday", "12")
	wantErr(t, err, fail.KindConflict, "already asked")
	_, err = w.svc.AskViewing(w.ctx, "ls_1", "tn_cy", "Monday", "10")
	wantErr(t, err, fail.KindConflict, "slot taken")

	_, err = w.svc.SetViewing(w.ctx, row.ID, "ld_ada", "maybe")
	wantErr(t, err, fail.KindInvalid, "bad status")
	_, err = w.svc.SetViewing(w.ctx, row.ID, "ld_eve", "set")
	wantErr(t, err, fail.KindDenied, "not yours")
	counts, _ := w.svc.Counts(w.ctx, "ld_ada")
	if counts.Viewings != 1 || counts.Repairs != 0 {
		t.Fatal(counts)
	}
	set, err := w.svc.SetViewing(w.ctx, row.ID, "ld_ada", "missed")
	if err != nil || set.Status != "missed" {
		t.Fatal(set, err)
	}
	_, err = w.svc.SetViewing(w.ctx, row.ID, "ld_ada", "set")
	wantErr(t, err, fail.KindConflict, "not asked")
	if _, err = w.svc.AskViewing(w.ctx, "ls_1", "tn_cy", "Monday", "10"); err != nil {
		t.Fatal("a missed slot is free again", err)
	}

	w.dir.mu.Lock()
	l := w.dir.listings["ls_1"]
	l.Taken = true
	w.dir.listings["ls_1"] = l
	w.dir.mu.Unlock()
	_, err = w.svc.AskViewing(w.ctx, "ls_1", "tn_bob", "Friday", "14")
	wantErr(t, err, fail.KindConflict, "taken")
	rows, err := w.svc.ViewingsFor(w.ctx, "ld_ada")
	if err != nil || len(rows) != 2 {
		t.Fatal(rows, err)
	}
}

func TestAPI(t *testing.T) {
	w := newWorld(t)
	router := web.NewRouter(web.Options{Service: "upkeep", Log: logx.Nop(), Reg: web.NewRegistry()})
	NewAPI(w.svc).Routes(router)
	call := func(method, path, body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
		return rec
	}
	if rec := call("POST", "/api/viewings", `{"listingId":"ls_1","tenantId":"tn_bob","day":"Monday","slot":"10"}`); rec.Code != http.StatusCreated {
		t.Fatal(rec.Code, rec.Body)
	}
	if rec := call("GET", "/api/viewings?landlord=ld_ada", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"viewings":[{`) {
		t.Fatal(rec.Code, rec.Body)
	}
	if rec := call("GET", "/internal/counts?landlord=ld_ada", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"viewings":1`) {
		t.Fatal(rec.Code, rec.Body)
	}
	if rec := call("GET", "/api/repairs?landlord=ld_none", ""); rec.Code != 404 {
		t.Fatal(rec.Code, rec.Body)
	}
	if rec := call("POST", "/api/repairs/fix", `{`); rec.Code != 400 {
		t.Fatal(rec.Code, rec.Body)
	}
}
