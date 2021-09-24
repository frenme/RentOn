package flats

import (
	"path/filepath"
	"testing"
)

func acceptedFlat(t *testing.T) (*Store, string, string, string, string) {
	t.Helper()
	store := Open(filepath.Join(t.TempDir(), "flats.json"))
	landlord, err := store.AddLandlord("Ada")
	if err != nil {
		t.Fatal(err)
	}
	tenant, err := store.AddTenant("Bob")
	if err != nil {
		t.Fatal(err)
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
	if err != nil {
		t.Fatal(err)
	}
	req, err := store.AddRequest(tenant.ID, listing.ID, "for the autumn", "September")
	if err != nil {
		t.Fatal(err)
	}
	return store, landlord.ID, tenant.ID, listing.ID, req.ID
}

func TestLeases(t *testing.T) {
	store, landlord, tenant, _, requestID := acceptedFlat(t)
	if _, err := store.OpenLease(requestID, landlord, 6, 2); err == nil || err.Error() != "not accepted" {
		t.Fatalf("early %v", err)
	}
	if _, err := store.Decide(requestID, landlord, true); err != nil {
		t.Fatal(err)
	}
	if _, err := store.OpenLease(requestID, landlord, 0, 1); err == nil || err.Error() != "bad months" {
		t.Fatalf("months %v", err)
	}
	if _, err := store.OpenLease(requestID, landlord, 6, 4); err == nil || err.Error() != "bad deposit" {
		t.Fatalf("deposit %v", err)
	}
	lease, err := store.OpenLease(requestID, landlord, 6, 2)
	if err != nil || lease.Deposit != 1800 || lease.Rent != 900 || lease.Status != "active" {
		t.Fatal(lease, err)
	}
	if _, err = store.OpenLease(requestID, landlord, 6, 1); err == nil || err.Error() != "already open" {
		t.Fatalf("again %v", err)
	}
	if _, err = store.IssueBill(lease.ID, landlord, "Monday"); err == nil || err.Error() != "bad month" {
		t.Fatalf("month %v", err)
	}
	bill, err := store.IssueBill(lease.ID, landlord, "September")
	if err != nil || bill.Amount != 900 || bill.Paid {
		t.Fatal(bill, err)
	}
	if _, err = store.IssueBill(lease.ID, landlord, "September"); err == nil || err.Error() != "already billed" {
		t.Fatalf("billed %v", err)
	}
	if _, err = store.PayBill(bill.ID, landlord); err == nil || err.Error() != "not yours" {
		t.Fatalf("pay landlord %v", err)
	}
	paid, err := store.PayBill(bill.ID, tenant)
	if err != nil || !paid.Paid {
		t.Fatal(paid, err)
	}
	if _, err = store.PayBill(bill.ID, tenant); err == nil || err.Error() != "already paid" {
		t.Fatalf("twice %v", err)
	}
	if _, err = store.EndLease(lease.ID, landlord); err == nil || err.Error() != "no notice" {
		t.Fatalf("end %v", err)
	}
	if _, err = store.GiveNotice(lease.ID, landlord); err == nil || err.Error() != "not yours" {
		t.Fatalf("notice %v", err)
	}
	noticed, err := store.GiveNotice(lease.ID, tenant)
	if err != nil || noticed.Status != "notice" {
		t.Fatal(noticed, err)
	}
	if _, err = store.EndLease(lease.ID, landlord); err == nil || err.Error() != "no keys" {
		t.Fatalf("keys %v", err)
	}
	rows, err := store.LeasesFor(tenant)
	if err != nil || len(rows) != 1 || rows[0].Status != "notice" {
		t.Fatal(rows, err)
	}
}
