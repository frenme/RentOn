package upkeep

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

func repairEvent(x Repair) contract.Repair {
	return contract.Repair{
		RepairID: x.ID, ListingID: x.ListingID, TenantID: x.TenantID, LandlordID: x.LandlordID,
		Title: x.Title, Open: x.Status == "open",
	}
}

func viewingEvent(x Viewing) contract.Viewing {
	return contract.Viewing{
		ViewingID: x.ID, ListingID: x.ListingID, TenantID: x.TenantID, LandlordID: x.LandlordID,
		Day: x.Day, Slot: x.Slot, Status: x.Status,
	}
}

func (s *Service) AskRepair(ctx context.Context, listingID, tenantID, title, detail string) (Repair, error) {
	cleanTitle, err := domain.Title(title)
	if err != nil {
		return Repair{}, err
	}
	cleanDetail, err := domain.Note(detail)
	if err != nil || cleanDetail == "" {
		return Repair{}, fail.Invalid("bad detail")
	}
	if _, err = s.dir.Tenant(ctx, tenantID); err != nil {
		return Repair{}, err
	}
	listing, err := s.dir.Listing(ctx, listingID)
	if err != nil {
		return Repair{}, err
	}
	row := Repair{
		ID: ids.New("rp"), ListingID: listingID, TenantID: tenantID, LandlordID: listing.LandlordID,
		Title: cleanTitle, Detail: cleanDetail, Status: "open",
	}
	err = store.InTx(ctx, s.db, func(tx *sql.Tx) error {
		r := repo{q: tx}
		active, err := r.tenancyActive(ctx, listingID, tenantID)
		if err != nil {
			return err
		}
		if !active {
			return fail.Denied("not yours")
		}
		if err = r.insertRepair(ctx, row); err != nil {
			if store.IsUnique(err, "repairs_one_open") {
				return fail.Conflict("already open")
			}
			return err
		}
		return events.Emit(ctx, tx, contract.RepairOpened, repairEvent(row))
	})
	return row, err
}

func (s *Service) FixRepair(ctx context.Context, id, landlordID string) (Repair, error) {
	var row Repair
	err := store.InTx(ctx, s.db, func(tx *sql.Tx) error {
		r := repo{q: tx}
		var err error
		if row, err = r.lockRepair(ctx, id); err != nil {
			return err
		}
		if row.LandlordID != landlordID {
			return fail.Denied("not yours")
		}
		if row.Status != "open" {
			return fail.Conflict("not open")
		}
		if err = r.fixRepair(ctx, id); err != nil {
			return err
		}
		row.Status = "fixed"
		return events.Emit(ctx, tx, contract.RepairFixed, repairEvent(row))
	})
	return row, err
}

func (s *Service) RepairsFor(ctx context.Context, landlordID string) ([]Repair, error) {
	if _, err := s.dir.Landlord(ctx, landlordID); err != nil {
		return nil, err
	}
	return s.read().repairsOf(ctx, landlordID)
}

func (s *Service) AskViewing(ctx context.Context, listingID, tenantID, day, slot string) (Viewing, error) {
	if !domain.Known(domain.Days, day) {
		return Viewing{}, fail.Invalid("bad day")
	}
	if !domain.Known(domain.Slots, slot) {
		return Viewing{}, fail.Invalid("bad slot")
	}
	if _, err := s.dir.Tenant(ctx, tenantID); err != nil {
		return Viewing{}, err
	}
	listing, err := s.dir.Listing(ctx, listingID)
	if err != nil {
		return Viewing{}, err
	}
	if listing.Taken {
		return Viewing{}, fail.Conflict("taken")
	}
	row := Viewing{
		ID: ids.New("vw"), ListingID: listingID, TenantID: tenantID, LandlordID: listing.LandlordID,
		Day: day, Slot: slot, Status: "asked",
	}
	err = store.InTx(ctx, s.db, func(tx *sql.Tx) error {
		if err := (repo{q: tx}).insertViewing(ctx, row); err != nil {
			switch {
			case store.IsUnique(err, "viewings_one_per_tenant"):
				return fail.Conflict("already asked")
			case store.IsUnique(err, "viewings_one_per_slot"):
				return fail.Conflict("slot taken")
			}
			return err
		}
		return events.Emit(ctx, tx, contract.ViewingAsked, viewingEvent(row))
	})
	return row, err
}

func (s *Service) SetViewing(ctx context.Context, id, landlordID, status string) (Viewing, error) {
	if status != "set" && status != "missed" {
		return Viewing{}, fail.Invalid("bad status")
	}
	var row Viewing
	err := store.InTx(ctx, s.db, func(tx *sql.Tx) error {
		r := repo{q: tx}
		var err error
		if row, err = r.lockViewing(ctx, id); err != nil {
			return err
		}
		if row.LandlordID != landlordID {
			return fail.Denied("not yours")
		}
		if row.Status != "asked" {
			return fail.Conflict("not asked")
		}
		if err = r.setViewing(ctx, id, status); err != nil {
			return err
		}
		row.Status = status
		return events.Emit(ctx, tx, contract.ViewingDecided, viewingEvent(row))
	})
	return row, err
}

func (s *Service) ViewingsFor(ctx context.Context, landlordID string) ([]Viewing, error) {
	if _, err := s.dir.Landlord(ctx, landlordID); err != nil {
		return nil, err
	}
	return s.read().viewingsOf(ctx, landlordID)
}

func (s *Service) Counts(ctx context.Context, landlordID string) (Counts, error) {
	return s.read().counts(ctx, landlordID)
}

func (s *Service) Handlers() map[string]events.Handler {
	return map[string]events.Handler{
		contract.HoldPlaced:   s.onHold(true),
		contract.HoldReleased: s.onHold(false),
	}
}

func (s *Service) onHold(active bool) events.Handler {
	return func(ctx context.Context, tx *sql.Tx, ev events.Event) error {
		var hold contract.Hold
		if err := ev.Decode(&hold); err != nil {
			return err
		}
		return repo{q: tx}.setTenancy(ctx, hold.ListingID, hold.TenantID, active, ev.Seq)
	}
}
