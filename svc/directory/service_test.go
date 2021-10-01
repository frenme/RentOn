package directory

import (
	"context"
	"database/sql"
	"encoding/json"
	"sync"
	"sync/atomic"
	"testing"

	"rent/contract"
	"rent/kit/events"
	"rent/kit/fail"
	"rent/kit/testkit"
)

func newService(t *testing.T) (*Service, *sql.DB) {
	t.Helper()
	db := testkit.DB(t, events.Migrations(), Migrations())
	return NewService(db), db
}

func flat(landlord string, title string, rent int) Draft {
	return Draft{LandlordID: landlord, Title: title, City: "Limassol", Street: "Germasogeia", Kind: "Flat", Rooms: 2, Floor: 2, Rent: rent, Furnished: true, About: "Two rooms and a balcony"}
}

func apply(t *testing.T, svc *Service, db *sql.DB, name string, seq int64, hold contract.Hold) {
	t.Helper()
	body, _ := json.Marshal(hold)
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	ev := events.Event{ID: "ev", Seq: seq, Name: name, Data: body}
	if err = svc.Handlers()[name](context.Background(), tx, ev); err != nil {
		t.Fatal(err)
	}
	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}
}

func TestListingRules(t *testing.T) {
	svc, _ := newService(t)
	ctx := context.Background()
	ada, err := svc.AddLandlord(ctx, "Ada")
	if err != nil {
		t.Fatal(err)
	}
	bad := flat(ada.ID, "Sea view", 900)
	bad.Street = ""
	if _, err = svc.AddListing(ctx, bad); err == nil || err.Error() != "bad street" {
		t.Fatal(err)
	}
	bad = flat(ada.ID, "Sea view", 0)
	if _, err = svc.AddListing(ctx, bad); err == nil || err.Error() != "bad rent" {
		t.Fatal(err)
	}
	bad = flat(ada.ID, "Sea view", 900)
	bad.Kind, bad.Rooms = "Studio", 2
	if _, err = svc.AddListing(ctx, bad); err == nil || err.Error() != "bad rooms" {
		t.Fatal(err)
	}
	if _, err = svc.AddListing(ctx, flat("ld_nobody", "Sea view", 900)); !fail.Has(err, fail.KindMissing) || err.Error() != "missing landlord" {
		t.Fatal(err)
	}
	cheap, err := svc.AddListing(ctx, flat(ada.ID, "Old town", 500))
	if err != nil || cheap.LandlordName != "Ada" || cheap.Taken {
		t.Fatal(cheap, err)
	}
	dear, err := svc.AddListing(ctx, flat(ada.ID, "Sea view", 900))
	if err != nil {
		t.Fatal(err)
	}
	house := flat(ada.ID, "Hill house", 700)
	house.Kind, house.City, house.Rooms, house.Furnished = "House", "Paphos", 3, false
	if _, err = svc.AddListing(ctx, house); err != nil {
		t.Fatal(err)
	}

	found, err := svc.Search(ctx, Query{City: "Limassol", Rooms: 2, MaxRent: 1000, Furnished: 1})
	if err != nil || len(found) != 2 || found[0].ID != cheap.ID || found[1].ID != dear.ID {
		t.Fatal("sorted by rent", found, err)
	}
	if found, _ = svc.Search(ctx, Query{City: "Limassol", Rooms: 3}); len(found) != 0 {
		t.Fatal("rooms")
	}
	if found, _ = svc.Search(ctx, Query{Furnished: 2}); len(found) != 1 || found[0].City != "Paphos" {
		t.Fatal("unfurnished", found)
	}
	mine, err := svc.ListingsByLandlord(ctx, ada.ID)
	if err != nil || len(mine) != 3 || mine[0].ID != cheap.ID {
		t.Fatal(mine, err)
	}
	if _, err = svc.ListingsByLandlord(ctx, "ld_nobody"); !fail.Has(err, fail.KindMissing) {
		t.Fatal(err)
	}
	board, err := svc.Board(ctx)
	if err != nil || len(board) != 4 || board[1].City != "Limassol" || board[1].Listings != 2 || board[3].Listings != 1 || board[0].Listings != 0 {
		t.Fatal(board, err)
	}
}

func TestTakenFollowsHoldEventsInOrder(t *testing.T) {
	svc, db := newService(t)
	ctx := context.Background()
	ada, _ := svc.AddLandlord(ctx, "Ada")
	item, err := svc.AddListing(ctx, flat(ada.ID, "Sea view", 900))
	if err != nil {
		t.Fatal(err)
	}
	hold := contract.Hold{ListingID: item.ID, TenantID: "tn_1", LandlordID: ada.ID}

	apply(t, svc, db, contract.HoldPlaced, 5, hold)
	if got, _ := svc.Listing(ctx, item.ID); !got.Taken {
		t.Fatal("listing should be taken")
	}
	apply(t, svc, db, contract.HoldReleased, 3, hold)
	if got, _ := svc.Listing(ctx, item.ID); !got.Taken {
		t.Fatal("an older event must not undo a newer one")
	}
	board, _ := svc.Board(ctx)
	if board[1].Listings != 0 {
		t.Fatal("taken listings leave the board", board)
	}
	if _, err = svc.ChangeRent(ctx, item.ID, ada.ID, 800); !fail.Has(err, fail.KindConflict) || err.Error() != "taken" {
		t.Fatal(err)
	}
	apply(t, svc, db, contract.HoldReleased, 9, hold)
	if got, _ := svc.Listing(ctx, item.ID); got.Taken {
		t.Fatal("listing should be free again")
	}
	apply(t, svc, db, contract.HoldPlaced, 9, hold)
	if got, _ := svc.Listing(ctx, item.ID); got.Taken {
		t.Fatal("the same sequence is applied only once")
	}
}

func TestRentChange(t *testing.T) {
	svc, db := newService(t)
	ctx := context.Background()
	ada, _ := svc.AddLandlord(ctx, "Ada")
	bob, _ := svc.AddLandlord(ctx, "Bob")
	item, _ := svc.AddListing(ctx, flat(ada.ID, "Sea view", 900))
	if _, err := svc.ChangeRent(ctx, item.ID, ada.ID, 9000); err == nil || err.Error() != "bad rent" {
		t.Fatal(err)
	}
	if _, err := svc.ChangeRent(ctx, "ls_nothing", ada.ID, 800); !fail.Has(err, fail.KindMissing) {
		t.Fatal(err)
	}
	if _, err := svc.ChangeRent(ctx, item.ID, bob.ID, 800); !fail.Has(err, fail.KindDenied) {
		t.Fatal(err)
	}
	if _, err := svc.ChangeRent(ctx, item.ID, ada.ID, 900); err == nil || err.Error() != "same rent" {
		t.Fatal(err)
	}
	change, err := svc.ChangeRent(ctx, item.ID, ada.ID, 850)
	if err != nil || change.Was != 900 || change.Now != 850 {
		t.Fatal(change, err)
	}
	if got, _ := svc.Listing(ctx, item.ID); got.Rent != 850 {
		t.Fatal(got)
	}
	var n int
	if err = db.QueryRow(`SELECT count(*) FROM outbox WHERE name = $1`, contract.ListingRepriced).Scan(&n); err != nil || n != 1 {
		t.Fatal("price change must be announced once", n, err)
	}
}

func TestReadingsOnlyGoUp(t *testing.T) {
	svc, _ := newService(t)
	ctx := context.Background()
	ada, _ := svc.AddLandlord(ctx, "Ada")
	bob, _ := svc.AddLandlord(ctx, "Bob")
	item, _ := svc.AddListing(ctx, flat(ada.ID, "Sea view", 900))
	if _, err := svc.AddReading(ctx, item.ID, ada.ID, "gas", 5); err == nil || err.Error() != "bad kind" {
		t.Fatal(err)
	}
	if _, err := svc.AddReading(ctx, item.ID, bob.ID, "power", 5); !fail.Has(err, fail.KindDenied) {
		t.Fatal(err)
	}
	if _, err := svc.AddReading(ctx, item.ID, ada.ID, "power", 100); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AddReading(ctx, item.ID, ada.ID, "power", 100); err == nil || err.Error() != "too low" {
		t.Fatal(err)
	}
	if _, err := svc.AddReading(ctx, item.ID, ada.ID, "water", 10); err != nil {
		t.Fatal("kinds are independent", err)
	}
	rows, err := svc.Readings(ctx, item.ID, ada.ID)
	if err != nil || len(rows) != 2 {
		t.Fatal(rows, err)
	}
	if _, err = svc.Readings(ctx, item.ID, bob.ID); !fail.Has(err, fail.KindDenied) {
		t.Fatal(err)
	}
}

func TestParallelReadingsKeepOneWinner(t *testing.T) {
	svc, _ := newService(t)
	ctx := context.Background()
	ada, _ := svc.AddLandlord(ctx, "Ada")
	item, _ := svc.AddListing(ctx, flat(ada.ID, "Sea view", 900))
	var wins int32
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := svc.AddReading(ctx, item.ID, ada.ID, "power", 500); err == nil {
				atomic.AddInt32(&wins, 1)
			}
		}()
	}
	wg.Wait()
	if wins != 1 {
		t.Fatal("exactly one writer wins", wins)
	}
}
