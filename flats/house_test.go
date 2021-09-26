package flats

import (
	"path/filepath"
	"testing"
)

func TestHouse(t *testing.T) {
	store, landlord, tenant, listing, requestID := acceptedFlat(t)
	if _, err := store.AddReading(listing, landlord, "gas", 10); err == nil || err.Error() != "bad kind" {
		t.Fatalf("kind %v", err)
	}
	if _, err := store.AddReading(listing, landlord, "power", -1); err == nil || err.Error() != "bad value" {
		t.Fatalf("value %v", err)
	}
	first, err := store.AddReading(listing, landlord, "power", 100)
	if err != nil || first.Value != 100 {
		t.Fatal(first, err)
	}
	if _, err = store.AddReading(listing, landlord, "power", 100); err == nil || err.Error() != "too low" {
		t.Fatalf("low %v", err)
	}
	if _, err = store.AddReading(listing, landlord, "power", 140); err != nil {
		t.Fatal(err)
	}
	if _, err = store.ChangeRent(listing, landlord, 900); err == nil || err.Error() != "same rent" {
		t.Fatalf("same %v", err)
	}
	changed, err := store.ChangeRent(listing, landlord, 950)
	if err != nil || changed.Was != 900 || changed.Now != 950 {
		t.Fatal(changed, err)
	}
	if _, err = store.Decide(requestID, landlord, true); err != nil {
		t.Fatal(err)
	}
	if _, err = store.ChangeRent(listing, landlord, 1000); err == nil || err.Error() != "taken" {
		t.Fatalf("taken %v", err)
	}
	lease, err := store.OpenLease(requestID, landlord, 3, 1)
	if err != nil || lease.Rent != 900 || lease.Deposit != 900 {
		t.Fatal(lease, err)
	}
	if _, err = store.HandKeys(lease.ID, landlord); err == nil || err.Error() != "not ready" {
		t.Fatalf("keys %v", err)
	}
	if _, err = store.CheckFlat(lease.ID, landlord, "", false); err == nil || err.Error() != "bad note" {
		t.Fatalf("note %v", err)
	}
	if _, err = store.CheckFlat(lease.ID, landlord, "paint chip", false); err != nil {
		t.Fatal(err)
	}
	if _, err = store.HandKeys(lease.ID, landlord); err == nil || err.Error() != "not ready" {
		t.Fatalf("still %v", err)
	}
	if _, err = store.CheckFlat(lease.ID, landlord, "paint fixed", true); err != nil {
		t.Fatal(err)
	}
	handed, err := store.HandKeys(lease.ID, landlord)
	if err != nil || !handed.Keys {
		t.Fatal(handed, err)
	}
	if _, err = store.HandKeys(lease.ID, landlord); err == nil || err.Error() != "already handed" {
		t.Fatalf("again %v", err)
	}
	bill, err := store.IssueBill(lease.ID, landlord, "October")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.GiveNotice(lease.ID, tenant); err != nil {
		t.Fatal(err)
	}
	if _, err = store.EndLease(lease.ID, landlord); err == nil || err.Error() != "unpaid" {
		t.Fatalf("unpaid %v", err)
	}
	if _, err = store.PayBill(bill.ID, tenant); err != nil {
		t.Fatal(err)
	}
	ended, err := store.EndLease(lease.ID, landlord)
	if err != nil || ended.Status != "ended" {
		t.Fatal(ended, err)
	}
	again := Open(store.path)
	rows, err := again.ReadingsFor(listing, landlord)
	if err != nil || len(rows) != 2 {
		t.Fatal(rows, err)
	}
	report, err := again.Statement(landlord)
	if err != nil || report.Collected != 900 || report.Leases != 0 || report.Deposit != 0 {
		t.Fatal(report, err)
	}
}

func TestOpenRent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "flats.json")
	store := Open(path)
	landlord, err := store.AddLandlord("Ada")
	if err != nil {
		t.Fatal(err)
	}
	listing, err := store.AddListing(Draft{
		LandlordID: landlord.ID,
		Title:      "Studio",
		City:       "Larnaca",
		Street:     "Finikoudes",
		Kind:       "Studio",
		Rooms:      1,
		Rent:       500,
	})
	if err != nil {
		t.Fatal(err)
	}
	tenant, err := store.AddTenant("Bob")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.AddRequest(tenant.ID, listing.ID, "", "November"); err != nil {
		t.Fatal(err)
	}
	report, err := store.Statement(landlord.ID)
	if err != nil || report.Collected != 0 || report.Viewings != 0 {
		t.Fatal(report, err)
	}
}
