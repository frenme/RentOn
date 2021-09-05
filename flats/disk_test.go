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
	if _, err = store.AddListing(landlord.ID, "Sea view", "Limassol", "", 2, 900); err == nil || err.Error() != "bad street" {
		t.Fatalf("street %v", err)
	}
	if _, err = store.AddListing(landlord.ID, "Sea view", "Limassol", "Germasogeia", 2, 0); err == nil || err.Error() != "bad rent" {
		t.Fatalf("rent %v", err)
	}
	listing, err := store.AddListing(landlord.ID, "Sea view", "Limassol", "Germasogeia", 2, 900)
	if err != nil {
		t.Fatal(err)
	}
	found := store.Search("Limassol", 2, 1000)
	if len(found) != 1 || found[0].ID != listing.ID {
		t.Fatal(found)
	}
	if len(store.Search("Limassol", 3, 0)) != 0 {
		t.Fatal("rooms")
	}
	req, err := store.AddRequest(tenant.ID, listing.ID, "from September")
	if err != nil {
		t.Fatal(err)
	}
	decided, err := store.Decide(req.ID, landlord.ID, true)
	if err != nil || decided.Status != "accepted" {
		t.Fatal(err)
	}
	if _, err = store.Decide(req.ID, landlord.ID, false); err == nil || err.Error() != "already decided" {
		t.Fatalf("decide %v", err)
	}
}
