package flats

import "testing"

func TestRepairs(t *testing.T) {
	store, landlord, tenant, listing, requestID := acceptedFlat(t)
	if _, err := store.Decide(requestID, landlord, true); err != nil {
		t.Fatal(err)
	}
	other, err := store.AddTenant("Cara")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.AskRepair(listing, other.ID, "Tap", "It drips"); err == nil || err.Error() != "not yours" {
		t.Fatalf("other %v", err)
	}
	if _, err = store.AskRepair(listing, tenant, "", "It drips"); err == nil || err.Error() != "bad title" {
		t.Fatalf("title %v", err)
	}
	if _, err = store.AskRepair(listing, tenant, "Tap", ""); err == nil || err.Error() != "bad detail" {
		t.Fatalf("detail %v", err)
	}
	row, err := store.AskRepair(listing, tenant, "Tap", "It drips")
	if err != nil || row.Status != "open" {
		t.Fatal(row, err)
	}
	if _, err = store.AskRepair(listing, tenant, "Lock", "Sticks"); err == nil || err.Error() != "already open" {
		t.Fatalf("open %v", err)
	}
	if _, err = store.FixRepair(row.ID, tenant); err == nil || err.Error() != "not yours" {
		t.Fatalf("fix %v", err)
	}
	fixed, err := store.FixRepair(row.ID, landlord)
	if err != nil || fixed.Status != "fixed" {
		t.Fatal(fixed, err)
	}
	free, err := store.AddListing(Draft{
		LandlordID: landlord,
		Title:      "Old house",
		City:       "Paphos",
		Street:     "Harbour",
		Kind:       "House",
		Rooms:      3,
		Floor:      0,
		Rent:       700,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.AskViewing(free.ID, tenant, "Sunday", "10"); err == nil || err.Error() != "bad day" {
		t.Fatalf("day %v", err)
	}
	if _, err = store.AskViewing(free.ID, tenant, "Monday", "11"); err == nil || err.Error() != "bad slot" {
		t.Fatalf("slot %v", err)
	}
	asked, err := store.AskViewing(free.ID, tenant, "Monday", "10")
	if err != nil || asked.Status != "asked" {
		t.Fatal(asked, err)
	}
	if _, err = store.AskViewing(free.ID, tenant, "Tuesday", "12"); err == nil || err.Error() != "already asked" {
		t.Fatalf("twice %v", err)
	}
	if _, err = store.AskViewing(free.ID, other.ID, "Monday", "10"); err == nil || err.Error() != "slot taken" {
		t.Fatalf("clash %v", err)
	}
	missed, err := store.SetViewing(asked.ID, landlord, "missed")
	if err != nil || missed.Status != "missed" {
		t.Fatal(missed, err)
	}
	if _, err = store.SetViewing(asked.ID, landlord, "set"); err == nil || err.Error() != "not asked" {
		t.Fatalf("again %v", err)
	}
	next, err := store.AskViewing(free.ID, other.ID, "Monday", "10")
	if err != nil || next.Status != "asked" {
		t.Fatal(next, err)
	}
	if _, err = store.SetViewing(next.ID, landlord, "later"); err == nil || err.Error() != "bad status" {
		t.Fatalf("status %v", err)
	}
	set, err := store.SetViewing(next.ID, landlord, "set")
	if err != nil || set.Status != "set" {
		t.Fatal(set, err)
	}
	rows, err := store.ViewingsFor(landlord)
	if err != nil || len(rows) != 2 {
		t.Fatal(rows, err)
	}
}
