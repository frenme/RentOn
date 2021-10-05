package leasing

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"sync"
	"testing"

	"rent/contract"
	"rent/kit/events"
	"rent/kit/fail"
	"rent/kit/testkit"
	"rent/svc/directory"
)

type fakeDir struct {
	people   map[string]directory.Person
	listings map[string]directory.Listing
}

func (f *fakeDir) person(id, role string) (directory.Person, error) {
	p, ok := f.people[id]
	if !ok || (role != "" && p.Role != role) {
		return directory.Person{}, fail.Missing("missing " + map[bool]string{true: "person", false: role}[role == ""])
	}
	return p, nil
}

func (f *fakeDir) Tenant(ctx context.Context, id string) (directory.Person, error) {
	return f.person(id, "tenant")
}

func (f *fakeDir) Landlord(ctx context.Context, id string) (directory.Person, error) {
	return f.person(id, "landlord")
}

func (f *fakeDir) Person(ctx context.Context, id string) (directory.Person, error) {
	return f.person(id, "")
}

func (f *fakeDir) Listing(ctx context.Context, id string) (directory.Listing, error) {
	l, ok := f.listings[id]
	if !ok {
		return directory.Listing{}, fail.Missing("missing listing")
	}
	return l, nil
}

type world struct {
	svc *Service
	db  *sql.DB
	ctx context.Context
}

func newWorld(t *testing.T) *world {
	t.Helper()
	db := testkit.DB(t, events.Migrations(), Migrations())
	dir := &fakeDir{
		people: map[string]directory.Person{
			"ld_ada": {ID: "ld_ada", Name: "Ada", Role: "landlord"},
			"ld_eve": {ID: "ld_eve", Name: "Eve", Role: "landlord"},
			"tn_bob": {ID: "tn_bob", Name: "Bob", Role: "tenant"},
			"tn_cy":  {ID: "tn_cy", Name: "Cy", Role: "tenant"},
			"tn_di":  {ID: "tn_di", Name: "Di", Role: "tenant"},
		},
		listings: map[string]directory.Listing{
			"ls_1": {ID: "ls_1", LandlordID: "ld_ada", Title: "Sea view", City: "Limassol", Street: "Germasogeia", Kind: "Flat", Rooms: 2, Floor: 2, Rent: 900, Furnished: true},
		},
	}
	return &world{svc: NewService(db, dir), db: db, ctx: context.Background()}
}

func (w *world) accepted(t *testing.T, tenant string) Request {
	t.Helper()
	req, err := w.svc.AddRequest(w.ctx, tenant, "ls_1", "from September", "September")
	if err != nil {
		t.Fatal(err)
	}
	if req, err = w.svc.Decide(w.ctx, req.ID, "ld_ada", true); err != nil {
		t.Fatal(err)
	}
	return req
}

func (w *world) lease(t *testing.T, months int) Lease {
	t.Helper()
	req := w.accepted(t, "tn_bob")
	lease, err := w.svc.OpenLease(w.ctx, req.ID, "ld_ada", months, 2)
	if err != nil {
		t.Fatal(err)
	}
	return lease
}

func (w *world) emitted(t *testing.T) []string {
	t.Helper()
	rows, err := w.db.Query(`SELECT name FROM outbox ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var names []string
	for rows.Next() {
		var name string
		if err = rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		names = append(names, name)
	}
	return names
}

func (w *world) repairEvent(t *testing.T, name, id string, open bool, seq int64) {
	t.Helper()
	body, _ := json.Marshal(contract.Repair{RepairID: id, ListingID: "ls_1", Open: open})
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

func TestRequestRules(t *testing.T) {
	w := newWorld(t)
	_, err := w.svc.AddRequest(w.ctx, "tn_bob", "ls_1", "x", "Monday")
	wantErr(t, err, fail.KindInvalid, "bad month")
	_, err = w.svc.AddRequest(w.ctx, "tn_bob", "ls_1", "<b>", "September")
	wantErr(t, err, fail.KindInvalid, "bad note")
	_, err = w.svc.AddRequest(w.ctx, "tn_nobody", "ls_1", "", "September")
	wantErr(t, err, fail.KindMissing, "missing tenant")
	_, err = w.svc.AddRequest(w.ctx, "tn_bob", "ls_9", "", "September")
	wantErr(t, err, fail.KindMissing, "missing listing")

	req, err := w.svc.AddRequest(w.ctx, "tn_bob", "ls_1", "from September", "September")
	if err != nil || req.Status != "pending" || req.Title != "Sea view" || req.TenantName != "Bob" || req.LandlordID != "ld_ada" {
		t.Fatal(req, err)
	}
	_, err = w.svc.AddRequest(w.ctx, "tn_bob", "ls_1", "", "October")
	wantErr(t, err, fail.KindConflict, "already asked")

	_, err = w.svc.Withdraw(w.ctx, req.ID, "tn_cy")
	wantErr(t, err, fail.KindDenied, "not yours")
	_, err = w.svc.Withdraw(w.ctx, "rq_none", "tn_bob")
	wantErr(t, err, fail.KindMissing, "missing request")
	got, err := w.svc.Withdraw(w.ctx, req.ID, "tn_bob")
	if err != nil || got.Status != "withdrawn" {
		t.Fatal(got, err)
	}
	_, err = w.svc.Withdraw(w.ctx, req.ID, "tn_bob")
	wantErr(t, err, fail.KindConflict, "already decided")
	if _, err = w.svc.AddRequest(w.ctx, "tn_bob", "ls_1", "", "October"); err != nil {
		t.Fatal("a withdrawn request can be asked again", err)
	}

	mine, err := w.svc.RequestsForTenant(w.ctx, "tn_bob")
	if err != nil || len(mine) != 2 || mine[0].Status != "withdrawn" {
		t.Fatal(mine, err)
	}
	theirs, err := w.svc.RequestsForLandlord(w.ctx, "ld_ada")
	if err != nil || len(theirs) != 2 {
		t.Fatal(theirs, err)
	}
	if _, err = w.svc.RequestsForLandlord(w.ctx, "tn_bob"); !fail.Has(err, fail.KindMissing) {
		t.Fatal("tenant is not a landlord", err)
	}
}

func TestAcceptPlacesHoldAndDeclinesTheRest(t *testing.T) {
	w := newWorld(t)
	first, _ := w.svc.AddRequest(w.ctx, "tn_bob", "ls_1", "", "September")
	second, _ := w.svc.AddRequest(w.ctx, "tn_cy", "ls_1", "", "October")
	third, _ := w.svc.AddRequest(w.ctx, "tn_di", "ls_1", "", "October")
	_, err := w.svc.Decide(w.ctx, first.ID, "ld_eve", true)
	wantErr(t, err, fail.KindDenied, "not yours")
	if _, err = w.svc.Decide(w.ctx, third.ID, "ld_ada", false); err != nil {
		t.Fatal(err)
	}
	got, err := w.svc.Decide(w.ctx, first.ID, "ld_ada", true)
	if err != nil || got.Status != "accepted" {
		t.Fatal(got, err)
	}
	other, _ := w.svc.RequestsForTenant(w.ctx, "tn_cy")
	if other[0].ID != second.ID || other[0].Status != "declined" {
		t.Fatal("other pending requests are declined", other)
	}
	_, err = w.svc.Decide(w.ctx, first.ID, "ld_ada", false)
	wantErr(t, err, fail.KindConflict, "already decided")
	_, err = w.svc.AddRequest(w.ctx, "tn_di", "ls_1", "", "October")
	wantErr(t, err, fail.KindConflict, "taken")

	names := strings.Join(w.emitted(t), ",")
	want := "request.created,request.created,request.created,request.decided,request.decided,hold.placed,request.decided"
	if names != want {
		t.Fatalf("events\n got %s\nwant %s", names, want)
	}
}

func TestOnlyOneAcceptWinsTheRace(t *testing.T) {
	w := newWorld(t)
	var reqs []Request
	for _, tenant := range []string{"tn_bob", "tn_cy", "tn_di"} {
		req, err := w.svc.AddRequest(w.ctx, tenant, "ls_1", "", "September")
		if err != nil {
			t.Fatal(err)
		}
		reqs = append(reqs, req)
	}
	var mu sync.Mutex
	var wins int
	var wg sync.WaitGroup
	for _, req := range reqs {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			if _, err := w.svc.Decide(w.ctx, id, "ld_ada", true); err == nil {
				mu.Lock()
				wins++
				mu.Unlock()
			}
		}(req.ID)
	}
	wg.Wait()
	var holds int
	if err := w.db.QueryRow(`SELECT count(*) FROM holds`).Scan(&holds); err != nil {
		t.Fatal(err)
	}
	if wins != 1 || holds != 1 {
		t.Fatal("one hold per listing", wins, holds)
	}
}

func TestLeaseRules(t *testing.T) {
	w := newWorld(t)
	req, _ := w.svc.AddRequest(w.ctx, "tn_bob", "ls_1", "", "September")
	_, err := w.svc.OpenLease(w.ctx, req.ID, "ld_ada", 0, 1)
	wantErr(t, err, fail.KindInvalid, "bad months")
	_, err = w.svc.OpenLease(w.ctx, req.ID, "ld_ada", 6, 4)
	wantErr(t, err, fail.KindInvalid, "bad deposit")
	_, err = w.svc.OpenLease(w.ctx, "rq_none", "ld_ada", 6, 1)
	wantErr(t, err, fail.KindMissing, "missing request")
	_, err = w.svc.OpenLease(w.ctx, req.ID, "ld_ada", 6, 1)
	wantErr(t, err, fail.KindConflict, "not accepted")
	if _, err = w.svc.Decide(w.ctx, req.ID, "ld_ada", true); err != nil {
		t.Fatal(err)
	}
	_, err = w.svc.OpenLease(w.ctx, req.ID, "ld_eve", 6, 1)
	wantErr(t, err, fail.KindDenied, "not yours")
	lease, err := w.svc.OpenLease(w.ctx, req.ID, "ld_ada", 6, 2)
	if err != nil || lease.Deposit != 1800 || lease.Rent != 900 || lease.Status != "active" || lease.MoveIn != "September" {
		t.Fatal(lease, err)
	}
	_, err = w.svc.OpenLease(w.ctx, req.ID, "ld_ada", 6, 2)
	wantErr(t, err, fail.KindConflict, "already open")

	mine, err := w.svc.LeasesFor(w.ctx, "tn_bob")
	if err != nil || len(mine) != 1 || mine[0].ID != lease.ID {
		t.Fatal(mine, err)
	}
	if _, err = w.svc.LeasesFor(w.ctx, "nobody"); !fail.Has(err, fail.KindMissing) {
		t.Fatal(err)
	}
}

func TestBillRules(t *testing.T) {
	w := newWorld(t)
	lease := w.lease(t, 2)
	_, err := w.svc.IssueBill(w.ctx, lease.ID, "ld_ada", "Monday")
	wantErr(t, err, fail.KindInvalid, "bad month")
	_, err = w.svc.IssueBill(w.ctx, lease.ID, "ld_eve", "September")
	wantErr(t, err, fail.KindDenied, "not yours")
	_, err = w.svc.IssueBill(w.ctx, "le_none", "ld_ada", "September")
	wantErr(t, err, fail.KindMissing, "missing lease")
	bill, err := w.svc.IssueBill(w.ctx, lease.ID, "ld_ada", "September")
	if err != nil || bill.Amount != 900 || bill.Paid {
		t.Fatal(bill, err)
	}
	_, err = w.svc.IssueBill(w.ctx, lease.ID, "ld_ada", "September")
	wantErr(t, err, fail.KindConflict, "already billed")
	if _, err = w.svc.IssueBill(w.ctx, lease.ID, "ld_ada", "October"); err != nil {
		t.Fatal(err)
	}
	_, err = w.svc.IssueBill(w.ctx, lease.ID, "ld_ada", "November")
	wantErr(t, err, fail.KindConflict, "too many")

	_, err = w.svc.PayBill(w.ctx, bill.ID, "tn_cy")
	wantErr(t, err, fail.KindDenied, "not yours")
	_, err = w.svc.PayBill(w.ctx, "bl_none", "tn_bob")
	wantErr(t, err, fail.KindMissing, "missing bill")
	paid, err := w.svc.PayBill(w.ctx, bill.ID, "tn_bob")
	if err != nil || !paid.Paid {
		t.Fatal(paid, err)
	}
	_, err = w.svc.PayBill(w.ctx, bill.ID, "tn_bob")
	wantErr(t, err, fail.KindConflict, "already paid")

	rows, err := w.svc.BillsFor(w.ctx, lease.ID, "tn_bob")
	if err != nil || len(rows) != 2 || !rows[0].Paid || rows[1].Paid {
		t.Fatal(rows, err)
	}
	if _, err = w.svc.BillsFor(w.ctx, lease.ID, "tn_cy"); !fail.Has(err, fail.KindDenied) {
		t.Fatal(err)
	}

	st, err := w.svc.Statement(w.ctx, "ld_ada")
	if err != nil || st.Collected != 900 || st.Unpaid != 1 || st.Deposit != 1800 || st.Leases != 1 {
		t.Fatal(st, err)
	}
	if _, err = w.svc.Statement(w.ctx, "tn_bob"); !fail.Has(err, fail.KindMissing) {
		t.Fatal(err)
	}
}

func TestMoveOutNeedsEverythingSettled(t *testing.T) {
	w := newWorld(t)
	lease := w.lease(t, 3)
	bill, _ := w.svc.IssueBill(w.ctx, lease.ID, "ld_ada", "September")

	_, err := w.svc.EndLease(w.ctx, lease.ID, "ld_ada")
	wantErr(t, err, fail.KindConflict, "no notice")
	_, err = w.svc.GiveNotice(w.ctx, lease.ID, "tn_cy")
	wantErr(t, err, fail.KindDenied, "not yours")
	noticed, err := w.svc.GiveNotice(w.ctx, lease.ID, "tn_bob")
	if err != nil || noticed.Status != "notice" {
		t.Fatal(noticed, err)
	}
	_, err = w.svc.GiveNotice(w.ctx, lease.ID, "tn_bob")
	wantErr(t, err, fail.KindConflict, "not active")

	_, err = w.svc.EndLease(w.ctx, lease.ID, "ld_ada")
	wantErr(t, err, fail.KindConflict, "unpaid")
	if _, err = w.svc.PayBill(w.ctx, bill.ID, "tn_bob"); err != nil {
		t.Fatal(err)
	}

	w.repairEvent(t, contract.RepairOpened, "rp_1", true, 10)
	_, err = w.svc.EndLease(w.ctx, lease.ID, "ld_ada")
	wantErr(t, err, fail.KindConflict, "open repair")
	w.repairEvent(t, contract.RepairFixed, "rp_1", false, 12)

	_, err = w.svc.EndLease(w.ctx, lease.ID, "ld_ada")
	wantErr(t, err, fail.KindConflict, "no keys")
	_, err = w.svc.HandKeys(w.ctx, lease.ID, "ld_ada")
	wantErr(t, err, fail.KindConflict, "not ready")
	if _, err = w.svc.CheckFlat(w.ctx, lease.ID, "ld_ada", "", true); err == nil || err.Error() != "bad note" {
		t.Fatal(err)
	}
	if _, err = w.svc.CheckFlat(w.ctx, lease.ID, "ld_ada", "scratched floor", false); err != nil {
		t.Fatal(err)
	}
	_, err = w.svc.HandKeys(w.ctx, lease.ID, "ld_ada")
	wantErr(t, err, fail.KindConflict, "not ready")
	row, err := w.svc.CheckFlat(w.ctx, lease.ID, "ld_ada", "all fine now", true)
	if err != nil || !row.Ok || row.Note != "all fine now" {
		t.Fatal(row, err)
	}
	if _, err = w.svc.HandKeys(w.ctx, lease.ID, "ld_ada"); err != nil {
		t.Fatal(err)
	}
	_, err = w.svc.HandKeys(w.ctx, lease.ID, "ld_ada")
	wantErr(t, err, fail.KindConflict, "already handed")
	_, err = w.svc.CheckFlat(w.ctx, lease.ID, "ld_ada", "again", true)
	wantErr(t, err, fail.KindConflict, "already handed")

	ended, err := w.svc.EndLease(w.ctx, lease.ID, "ld_ada")
	if err != nil || ended.Status != "ended" {
		t.Fatal(ended, err)
	}
	_, err = w.svc.IssueBill(w.ctx, lease.ID, "ld_ada", "October")
	wantErr(t, err, fail.KindConflict, "already ended")

	names := w.emitted(t)
	if len(names) < 2 || names[len(names)-2] != contract.LeaseEnded || names[len(names)-1] != contract.HoldReleased {
		t.Fatal("moving out frees the flat", names)
	}
	again, err := w.svc.AddRequest(w.ctx, "tn_cy", "ls_1", "next year", "January")
	if err != nil {
		t.Fatal("the flat can be asked for again", err)
	}
	if _, err = w.svc.Decide(w.ctx, again.ID, "ld_ada", true); err != nil {
		t.Fatal("and given to the next tenant", err)
	}
}

func TestRepairEventsAreOrdered(t *testing.T) {
	w := newWorld(t)
	w.repairEvent(t, contract.RepairOpened, "rp_1", true, 5)
	w.repairEvent(t, contract.RepairFixed, "rp_1", false, 3)
	n, _ := repo{q: w.db}.openRepairs(w.ctx, "ls_1")
	if n != 1 {
		t.Fatal("a stale event must be ignored", n)
	}
	w.repairEvent(t, contract.RepairFixed, "rp_1", false, 8)
	if n, _ = (repo{q: w.db}).openRepairs(w.ctx, "ls_1"); n != 0 {
		t.Fatal("a newer event wins", n)
	}
}
