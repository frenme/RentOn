package flats

import (
	"path/filepath"
	"testing"
)

func TestFlatRules(t *testing.T) {
	store := Open(filepath.Join(t.TempDir(), "store.json"))
	landlord, err := store.AddLandlord("Ada")
	if err != nil {
		t.Fatal(err)
	}
	tenant, err := store.AddTenant("Bob")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.AddListing(Draft{LandlordID: landlord.ID, Title: "Sea view", City: "Limassol", Street: "", Kind: "Flat", Rooms: 2, Rent: 900}); err == nil || err.Error() != "bad street" {
		t.Fatalf("street %v", err)
	}
	if _, err = store.AddListing(Draft{LandlordID: landlord.ID, Title: "Sea view", City: "Limassol", Street: "Germasogeia", Kind: "Flat", Rooms: 2, Rent: 0}); err == nil || err.Error() != "bad rent" {
		t.Fatalf("rent %v", err)
	}
	if _, err = store.AddListing(Draft{LandlordID: landlord.ID, Title: "Sea view", City: "Limassol", Street: "Germasogeia", Kind: "Studio", Rooms: 2, Rent: 900}); err == nil || err.Error() != "bad rooms" {
		t.Fatalf("studio %v", err)
	}
	listing, err := store.AddListing(Draft{
		LandlordID: landlord.ID,
		Title:      "Sea view",
		City:       "Limassol",
		Street:     "Germasogeia",
		Kind:       "Flat",
		About:      "Two rooms and a balcony",
		Rooms:      2,
		Floor:      2,
		Rent:       900,
		Furnished:  true,
	})
	if err != nil || !listing.Furnished || listing.Floor != 2 {
		t.Fatal(listing, err)
	}
	found := store.Search(Query{City: "Limassol", Rooms: 2, MaxRent: 1000, Furnished: 1})
	if len(found) != 1 || found[0].ID != listing.ID {
		t.Fatal(found)
	}
	if len(store.Search(Query{City: "Limassol", Rooms: 3})) != 0 {
		t.Fatal("rooms")
	}
	if len(store.Search(Query{City: "Limassol", Furnished: 2})) != 0 {
		t.Fatal("furnished")
	}
	if _, err = store.AddRequest(tenant.ID, listing.ID, "from September", "Monday"); err == nil || err.Error() != "bad month" {
		t.Fatalf("month %v", err)
	}
	req, err := store.AddRequest(tenant.ID, listing.ID, "from September", "September")
	if err != nil || req.MoveIn != "September" {
		t.Fatal(req, err)
	}
	if _, err = store.AddRequest(tenant.ID, listing.ID, "", "October"); err == nil || err.Error() != "already asked" {
		t.Fatalf("asked %v", err)
	}
	board := store.Board()
	if len(board) != 4 || board[1].City != "Limassol" || board[1].Listings != 1 {
		t.Fatal(board)
	}
	cara, err := store.AddTenant("Cara")
	if err != nil {
		t.Fatal(err)
	}
	waiting, err := store.AddRequest(cara.ID, listing.ID, "soon", "October")
	if err != nil {
		t.Fatal(err)
	}
	decided, err := store.Decide(req.ID, landlord.ID, true)
	if err != nil || decided.Status != "accepted" {
		t.Fatal(err)
	}
	caraRows, err := store.RequestsForTenant(cara.ID)
	if err != nil || len(caraRows) != 1 || caraRows[0].ID != waiting.ID || caraRows[0].Status != "declined" {
		t.Fatal(caraRows, err)
	}
	if _, err = store.AddRequest(cara.ID, listing.ID, "", "November"); err == nil || err.Error() != "taken" {
		t.Fatalf("taken %v", err)
	}
	if store.Board()[1].Listings != 0 {
		t.Fatal("taken still listed")
	}
	if _, err = store.Decide(req.ID, landlord.ID, false); err == nil || err.Error() != "already decided" {
		t.Fatalf("decide %v", err)
	}
	other, err := store.AddListing(Draft{
		LandlordID: landlord.ID,
		Title:      "Old town",
		City:       "Nicosia",
		Street:     "Ledra",
		Kind:       "Studio",
		Rooms:      1,
		Rent:       700,
	})
	if err != nil {
		t.Fatal(err)
	}
	ask, err := store.AddRequest(tenant.ID, other.ID, "", "October")
	if err != nil {
		t.Fatal(err)
	}
	gone, err := store.Withdraw(ask.ID, tenant.ID)
	if err != nil || gone.Status != "withdrawn" {
		t.Fatal(gone, err)
	}
	if _, err = store.Withdraw(ask.ID, tenant.ID); err == nil || err.Error() != "already decided" {
		t.Fatalf("withdraw %v", err)
	}
}

func TestListingLimits(t *testing.T) {
	store := Open(filepath.Join(t.TempDir(), "store.json"))
	landlord, err := store.AddLandlord("Ada")
	if err != nil {
		t.Fatal(err)
	}
	base := Draft{LandlordID: landlord.ID, Title: "Sea view", City: "Paphos", Street: "Harbour", Kind: "Flat", Rooms: 2, Rent: 900}
	base.Rent = 8001
	if _, err = store.AddListing(base); err == nil || err.Error() != "bad rent" {
		t.Fatalf("cap %v", err)
	}
	base.Rent = 900
	base.Floor = 9
	if _, err = store.AddListing(base); err == nil || err.Error() != "bad floor" {
		t.Fatalf("floor %v", err)
	}
	base.Floor = 1
	base.About = "nope!"
	if _, err = store.AddListing(base); err == nil || err.Error() != "bad about" {
		t.Fatalf("about %v", err)
	}
	base.About = ""
	base.Kind = "Loft"
	if _, err = store.AddListing(base); err == nil || err.Error() != "bad kind" {
		t.Fatalf("kind %v", err)
	}
	base.Kind = "House"
	base.Title = "Stone house"
	base.Rent = 1400
	if _, err = store.AddListing(base); err != nil {
		t.Fatal(err)
	}
	base.Title = "Small house"
	base.Rent = 800
	base.Rooms = 3
	if _, err = store.AddListing(base); err != nil {
		t.Fatal(err)
	}
	found := store.Search(Query{City: "Paphos", Kind: "House"})
	if len(found) != 2 || found[0].Rent != 800 || found[1].Rent != 1400 {
		t.Fatal(found)
	}
}
