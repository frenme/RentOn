package leasing

import (
	"context"
	"database/sql"

	"rent/contract"
	"rent/domain"
	"rent/kit/events"
	"rent/kit/fail"
	"rent/kit/ids"
	"rent/kit/store"
	"rent/svc/directory"
)

type Directory interface {
	Tenant(ctx context.Context, id string) (directory.Person, error)
	Landlord(ctx context.Context, id string) (directory.Person, error)
	Person(ctx context.Context, id string) (directory.Person, error)
	Listing(ctx context.Context, id string) (directory.Listing, error)
}

type Service struct {
	db  *sql.DB
	dir Directory
}

func NewService(db *sql.DB, dir Directory) *Service {
	return &Service{db: db, dir: dir}
}

func (s *Service) read() repo {
	return repo{q: s.db}
}

func requestEvent(q Request) contract.Request {
	return contract.Request{
		RequestID: q.ID, ListingID: q.ListingID, Title: q.Title, TenantID: q.TenantID,
		TenantName: q.TenantName, LandlordID: q.LandlordID, Status: q.Status,
	}
}

func holdEvent(q Request) contract.Hold {
	return contract.Hold{ListingID: q.ListingID, RequestID: q.ID, TenantID: q.TenantID, LandlordID: q.LandlordID, Title: q.Title}
}

func (s *Service) AddRequest(ctx context.Context, tenantID, listingID, note, moveIn string) (Request, error) {
	clean, err := domain.Note(note)
	if err != nil {
		return Request{}, err
	}
	if !domain.Known(domain.Months, moveIn) {
		return Request{}, fail.Invalid("bad month")
	}
	tenant, err := s.dir.Tenant(ctx, tenantID)
	if err != nil {
		return Request{}, err
	}
	listing, err := s.dir.Listing(ctx, listingID)
	if err != nil {
		return Request{}, err
	}
	req := Request{
		ID: ids.New("rq"), ListingID: listing.ID, Title: listing.Title, City: listing.City, Street: listing.Street,
		Kind: listing.Kind, Rooms: listing.Rooms, Floor: listing.Floor, Rent: listing.Rent, Furnished: listing.Furnished,
		TenantID: tenant.ID, TenantName: tenant.Name, LandlordID: listing.LandlordID, Note: clean, MoveIn: moveIn,
		Status: "pending",
	}
	err = store.InTx(ctx, s.db, func(tx *sql.Tx) error {
		r := repo{q: tx}
		if err := r.lockListing(ctx, listingID); err != nil {
			return err
		}
		held, err := r.holdExists(ctx, listingID)
		if err != nil {
			return err
		}
		if held {
			return fail.Conflict("taken")
		}
		if err = r.insertRequest(ctx, req); err != nil {
			if store.IsUnique(err, "requests_one_pending") {
				return fail.Conflict("already asked")
			}
			return err
		}
		return events.Emit(ctx, tx, contract.RequestCreated, requestEvent(req))
	})
	return req, err
}

func (s *Service) RequestsForTenant(ctx context.Context, tenantID string) ([]Request, error) {
	if _, err := s.dir.Tenant(ctx, tenantID); err != nil {
		return nil, err
	}
	return s.read().requests(ctx, "tenant_id", tenantID)
}

func (s *Service) RequestsForLandlord(ctx context.Context, landlordID string) ([]Request, error) {
	if _, err := s.dir.Landlord(ctx, landlordID); err != nil {
		return nil, err
	}
	return s.read().requests(ctx, "landlord_id", landlordID)
}

func (s *Service) Withdraw(ctx context.Context, requestID, tenantID string) (Request, error) {
	var req Request
	err := store.InTx(ctx, s.db, func(tx *sql.Tx) error {
		r := repo{q: tx}
		var err error
		if req, err = r.request(ctx, requestID, true); err != nil {
			return err
		}
		if req.TenantID != tenantID {
			return fail.Denied("not yours")
		}
		if req.Status != "pending" {
			return fail.Conflict("already decided")
		}
		if err = r.setRequestStatus(ctx, requestID, "withdrawn"); err != nil {
			return err
		}
		req.Status = "withdrawn"
		return events.Emit(ctx, tx, contract.RequestDecided, requestEvent(req))
	})
	return req, err
}

func (s *Service) Decide(ctx context.Context, requestID, landlordID string, accept bool) (Request, error) {
	var req Request
	err := store.InTx(ctx, s.db, func(tx *sql.Tx) error {
		r := repo{q: tx}
		var err error
		if req, err = r.request(ctx, requestID, true); err != nil {
			return err
		}
		if req.LandlordID != landlordID {
			return fail.Denied("not yours")
		}
		if req.Status != "pending" {
			return fail.Conflict("already decided")
		}
		if !accept {
			if err = r.setRequestStatus(ctx, requestID, "declined"); err != nil {
				return err
			}
			req.Status = "declined"
			return events.Emit(ctx, tx, contract.RequestDecided, requestEvent(req))
		}
		if err = r.lockListing(ctx, req.ListingID); err != nil {
			return err
		}
		if err = r.insertHold(ctx, req); err != nil {
			if store.IsUnique(err, "") {
				return fail.Conflict("taken")
			}
			return err
		}
		if err = r.setRequestStatus(ctx, requestID, "accepted"); err != nil {
			return err
		}
		req.Status = "accepted"
		if err = events.Emit(ctx, tx, contract.RequestDecided, requestEvent(req)); err != nil {
			return err
		}
		if err = events.Emit(ctx, tx, contract.HoldPlaced, holdEvent(req)); err != nil {
			return err
		}
		others, err := r.declineOthers(ctx, req.ListingID, requestID)
		if err != nil {
			return err
		}
		for _, other := range others {
			if err = events.Emit(ctx, tx, contract.RequestDecided, requestEvent(other)); err != nil {
				return err
			}
		}
		return nil
	})
	return req, err
}

func (s *Service) OpenLease(ctx context.Context, requestID, landlordID string, months, depositMonths int) (Lease, error) {
	if months < 1 || months > 12 {
		return Lease{}, fail.Invalid("bad months")
	}
	if depositMonths < 0 || depositMonths > 3 {
		return Lease{}, fail.Invalid("bad deposit")
	}
	var lease Lease
	err := store.InTx(ctx, s.db, func(tx *sql.Tx) error {
		r := repo{q: tx}
		req, err := r.request(ctx, requestID, true)
		if err != nil {
			return err
		}
		if req.LandlordID != landlordID {
			return fail.Denied("not yours")
		}
		if req.Status != "accepted" {
			return fail.Conflict("not accepted")
		}
		lease = Lease{
			ID: ids.New("le"), RequestID: requestID, ListingID: req.ListingID, TenantID: req.TenantID,
			LandlordID: landlordID, Months: months, Rent: req.Rent, Deposit: req.Rent * depositMonths,
			MoveIn: req.MoveIn, Status: "active", Title: req.Title,
		}
		if err = r.insertLease(ctx, lease); err != nil {
			if store.IsUnique(err, "") {
				return fail.Conflict("already open")
			}
			return err
		}
		return events.Emit(ctx, tx, contract.LeaseOpened, leaseEvent(lease))
	})
	return lease, err
}

func leaseEvent(l Lease) contract.Lease {
	return contract.Lease{
		LeaseID: l.ID, ListingID: l.ListingID, Title: l.Title, TenantID: l.TenantID,
		LandlordID: l.LandlordID, Months: l.Months, Rent: l.Rent,
	}
}

func live(l Lease) bool {
	return l.Status == "active" || l.Status == "notice"
}

func (s *Service) IssueBill(ctx context.Context, leaseID, landlordID, month string) (Bill, error) {
	if !domain.Known(domain.Months, month) {
		return Bill{}, fail.Invalid("bad month")
	}
	var bill Bill
	err := store.InTx(ctx, s.db, func(tx *sql.Tx) error {
		r := repo{q: tx}
		lease, err := r.lease(ctx, leaseID, true)
		if err != nil {
			return err
		}
		if lease.LandlordID != landlordID {
			return fail.Denied("not yours")
		}
		if !live(lease) {
			return fail.Conflict("already ended")
		}
		total, same, err := r.billCount(ctx, leaseID, month)
		if err != nil {
			return err
		}
		if same {
			return fail.Conflict("already billed")
		}
		if total >= lease.Months {
			return fail.Conflict("too many")
		}
		bill = Bill{ID: ids.New("bl"), LeaseID: leaseID, Month: month, Amount: lease.Rent}
		if err = r.insertBill(ctx, bill); err != nil {
			if store.IsUnique(err, "bills_once") {
				return fail.Conflict("already billed")
			}
			return err
		}
		return events.Emit(ctx, tx, contract.BillIssued, billEvent(bill, lease))
	})
	return bill, err
}

func billEvent(b Bill, l Lease) contract.Bill {
	return contract.Bill{
		BillID: b.ID, LeaseID: b.LeaseID, Title: l.Title, TenantID: l.TenantID,
		LandlordID: l.LandlordID, Month: b.Month, Amount: b.Amount,
	}
}

func (s *Service) PayBill(ctx context.Context, billID, tenantID string) (Bill, error) {
	var bill Bill
	err := store.InTx(ctx, s.db, func(tx *sql.Tx) error {
		r := repo{q: tx}
		var lease Lease
		var err error
		if bill, lease, err = r.billWithLease(ctx, billID); err != nil {
			return err
		}
		if lease.Status == "ended" {
			return fail.Conflict("already ended")
		}
		if lease.TenantID != tenantID {
			return fail.Denied("not yours")
		}
		if bill.Paid {
			return fail.Conflict("already paid")
		}
		if err = r.markPaid(ctx, billID); err != nil {
			return err
		}
		bill.Paid = true
		return events.Emit(ctx, tx, contract.BillPaid, billEvent(bill, lease))
	})
	return bill, err
}

func (s *Service) GiveNotice(ctx context.Context, leaseID, tenantID string) (Lease, error) {
	var lease Lease
	err := store.InTx(ctx, s.db, func(tx *sql.Tx) error {
		r := repo{q: tx}
		var err error
		if lease, err = r.lease(ctx, leaseID, true); err != nil {
			return err
		}
		if lease.TenantID != tenantID {
			return fail.Denied("not yours")
		}
		if lease.Status != "active" {
			return fail.Conflict("not active")
		}
		if err = r.setLeaseStatus(ctx, leaseID, "notice"); err != nil {
			return err
		}
		lease.Status = "notice"
		return events.Emit(ctx, tx, contract.LeaseNoticed, leaseEvent(lease))
	})
	return lease, err
}

func (s *Service) EndLease(ctx context.Context, leaseID, landlordID string) (Lease, error) {
	var lease Lease
	err := store.InTx(ctx, s.db, func(tx *sql.Tx) error {
		r := repo{q: tx}
		var err error
		if lease, err = r.lease(ctx, leaseID, true); err != nil {
			return err
		}
		if lease.LandlordID != landlordID {
			return fail.Denied("not yours")
		}
		if lease.Status != "notice" {
			return fail.Conflict("no notice")
		}
		unpaid, err := r.unpaidBills(ctx, leaseID)
		if err != nil {
			return err
		}
		if unpaid > 0 {
			return fail.Conflict("unpaid")
		}
		repairs, err := r.openRepairs(ctx, lease.ListingID)
		if err != nil {
			return err
		}
		if repairs > 0 {
			return fail.Conflict("open repair")
		}
		if !lease.Keys {
			return fail.Conflict("no keys")
		}
		if err = r.setLeaseStatus(ctx, leaseID, "ended"); err != nil {
			return err
		}
		if err = r.deleteHold(ctx, lease.ListingID, lease.RequestID); err != nil {
			return err
		}
		lease.Status = "ended"
		if err = events.Emit(ctx, tx, contract.LeaseEnded, leaseEvent(lease)); err != nil {
			return err
		}
		return events.Emit(ctx, tx, contract.HoldReleased, contract.Hold{
			ListingID: lease.ListingID, RequestID: lease.RequestID, TenantID: lease.TenantID,
			LandlordID: lease.LandlordID, Title: lease.Title,
		})
	})
	return lease, err
}

func (s *Service) CheckFlat(ctx context.Context, leaseID, landlordID, note string, ok bool) (Inspection, error) {
	clean, err := domain.Note(note)
	if err != nil || clean == "" {
		return Inspection{}, fail.Invalid("bad note")
	}
	var row Inspection
	err = store.InTx(ctx, s.db, func(tx *sql.Tx) error {
		r := repo{q: tx}
		lease, err := r.lease(ctx, leaseID, true)
		if err != nil {
			return err
		}
		if lease.LandlordID != landlordID {
			return fail.Denied("not yours")
		}
		if !live(lease) {
			return fail.Conflict("already ended")
		}
		if lease.Keys {
			return fail.Conflict("already handed")
		}
		row, err = r.saveInspection(ctx, Inspection{ID: ids.New("in"), LeaseID: leaseID, LandlordID: landlordID, Note: clean, Ok: ok})
		return err
	})
	return row, err
}

func (s *Service) HandKeys(ctx context.Context, leaseID, landlordID string) (Lease, error) {
	var lease Lease
	err := store.InTx(ctx, s.db, func(tx *sql.Tx) error {
		r := repo{q: tx}
		var err error
		if lease, err = r.lease(ctx, leaseID, true); err != nil {
			return err
		}
		if lease.LandlordID != landlordID {
			return fail.Denied("not yours")
		}
		if !live(lease) {
			return fail.Conflict("already ended")
		}
		if lease.Keys {
			return fail.Conflict("already handed")
		}
		ready, err := r.inspectionOK(ctx, leaseID)
		if err != nil {
			return err
		}
		if !ready {
			return fail.Conflict("not ready")
		}
		if err = r.setKeys(ctx, leaseID); err != nil {
			return err
		}
		lease.Keys = true
		return events.Emit(ctx, tx, contract.KeysHanded, leaseEvent(lease))
	})
	return lease, err
}

func (s *Service) LeasesFor(ctx context.Context, personID string) ([]Lease, error) {
	if _, err := s.dir.Person(ctx, personID); err != nil {
		return nil, err
	}
	return s.read().leasesOf(ctx, personID)
}

func (s *Service) BillsFor(ctx context.Context, leaseID, personID string) ([]Bill, error) {
	lease, err := s.read().lease(ctx, leaseID, false)
	if err != nil {
		return nil, err
	}
	if personID != lease.LandlordID && personID != lease.TenantID {
		return nil, fail.Denied("not yours")
	}
	return s.read().bills(ctx, leaseID)
}

func (s *Service) Statement(ctx context.Context, landlordID string) (Statement, error) {
	if _, err := s.dir.Landlord(ctx, landlordID); err != nil {
		return Statement{}, err
	}
	return s.read().statement(ctx, landlordID)
}

func (s *Service) Handlers() map[string]events.Handler {
	return map[string]events.Handler{
		contract.RepairOpened: s.onRepair,
		contract.RepairFixed:  s.onRepair,
	}
}

func (s *Service) onRepair(ctx context.Context, tx *sql.Tx, ev events.Event) error {
	var repair contract.Repair
	if err := ev.Decode(&repair); err != nil {
		return err
	}
	return repo{q: tx}.setRepair(ctx, repair.RepairID, repair.ListingID, repair.Open, ev.Seq)
}
