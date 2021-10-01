package directory

import (
	"context"
	"database/sql"

	"rent/contract"
	"rent/domain"
	"rent/kit/events"
	"rent/kit/fail"
	"rent/kit/ids"
	"rent/kit/store"
)

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

func (s *Service) read() repo {
	return repo{q: s.db}
}

func (s *Service) AddLandlord(ctx context.Context, name string) (Person, error) {
	return s.addPerson(ctx, "landlords", "ld", name)
}

func (s *Service) AddTenant(ctx context.Context, name string) (Person, error) {
	return s.addPerson(ctx, "tenants", "tn", name)
}

func (s *Service) addPerson(ctx context.Context, table, prefix, name string) (Person, error) {
	clean, err := domain.Name(name)
	if err != nil {
		return Person{}, err
	}
	person := Person{ID: ids.New(prefix), Name: clean}
	if err = s.read().addPerson(ctx, table, person.ID, person.Name); err != nil {
		return Person{}, err
	}
	return person, nil
}

func (s *Service) Landlord(ctx context.Context, id string) (Person, error) {
	return s.read().person(ctx, "landlords", id)
}

func (s *Service) Tenant(ctx context.Context, id string) (Person, error) {
	return s.read().person(ctx, "tenants", id)
}

func (s *Service) Person(ctx context.Context, id string) (Person, error) {
	return s.read().anyPerson(ctx, id)
}

func (s *Service) Listing(ctx context.Context, id string) (Listing, error) {
	return s.read().listing(ctx, id)
}

func (s *Service) AddListing(ctx context.Context, d Draft) (Listing, error) {
	if !domain.Known(domain.Cities, d.City) {
		return Listing{}, fail.Invalid("bad city")
	}
	if !domain.Known(domain.Kinds, d.Kind) {
		return Listing{}, fail.Invalid("bad kind")
	}
	var err error
	if d.Title, err = domain.Title(d.Title); err != nil {
		return Listing{}, err
	}
	if d.Street, err = domain.Street(d.Street); err != nil {
		return Listing{}, err
	}
	if d.About, err = domain.About(d.About); err != nil {
		return Listing{}, err
	}
	if d.Rooms < 1 || d.Rooms > 4 || (d.Kind == "Studio" && d.Rooms != 1) {
		return Listing{}, fail.Invalid("bad rooms")
	}
	if d.Floor < 0 || d.Floor > 8 {
		return Listing{}, fail.Invalid("bad floor")
	}
	if d.Rent < 1 || d.Rent > 8000 {
		return Listing{}, fail.Invalid("bad rent")
	}
	if _, err = s.Landlord(ctx, d.LandlordID); err != nil {
		return Listing{}, err
	}
	id := ids.New("ls")
	if err = s.read().insertListing(ctx, id, d); err != nil {
		return Listing{}, err
	}
	return s.read().listing(ctx, id)
}

func (s *Service) ListingsByLandlord(ctx context.Context, landlordID string) ([]Listing, error) {
	if _, err := s.Landlord(ctx, landlordID); err != nil {
		return nil, err
	}
	return s.read().listings(ctx, ` WHERE l.landlord_id = $1`, ` ORDER BY l.seq`, landlordID)
}

func (s *Service) Search(ctx context.Context, q Query) ([]Listing, error) {
	return s.read().search(ctx, q)
}

func (s *Service) Board(ctx context.Context) ([]CityRow, error) {
	counts, err := s.read().board(ctx)
	if err != nil {
		return nil, err
	}
	rows := make([]CityRow, 0, len(domain.Cities))
	for _, city := range domain.Cities {
		rows = append(rows, CityRow{City: city, Note: cityNote(city), Listings: counts[city]})
	}
	return rows, nil
}

func (s *Service) ChangeRent(ctx context.Context, listingID, landlordID string, rent int) (PriceChange, error) {
	if rent < 1 || rent > 8000 {
		return PriceChange{}, fail.Invalid("bad rent")
	}
	var change PriceChange
	err := store.InTx(ctx, s.db, func(tx *sql.Tx) error {
		r := repo{q: tx}
		listing, err := r.lockListing(ctx, listingID)
		if err != nil {
			return err
		}
		if listing.LandlordID != landlordID {
			return fail.Denied("not yours")
		}
		if listing.Taken {
			return fail.Conflict("taken")
		}
		if listing.Rent == rent {
			return fail.Conflict("same rent")
		}
		change = PriceChange{ID: ids.New("pc"), ListingID: listingID, LandlordID: landlordID, Was: listing.Rent, Now: rent}
		if err = r.setRent(ctx, listingID, rent); err != nil {
			return err
		}
		if err = r.addChange(ctx, change); err != nil {
			return err
		}
		return events.Emit(ctx, tx, contract.ListingRepriced, contract.Repriced{
			ListingID: listingID, LandlordID: landlordID, Title: listing.Title, Was: listing.Rent, Now: rent,
		})
	})
	return change, err
}

func (s *Service) AddReading(ctx context.Context, listingID, landlordID, kind string, value int) (Reading, error) {
	if kind != "power" && kind != "water" {
		return Reading{}, fail.Invalid("bad kind")
	}
	if value < 0 || value > 99999 {
		return Reading{}, fail.Invalid("bad value")
	}
	row := Reading{ID: ids.New("rd"), ListingID: listingID, LandlordID: landlordID, Kind: kind, Value: value}
	err := store.InTx(ctx, s.db, func(tx *sql.Tx) error {
		r := repo{q: tx}
		listing, err := r.lockListing(ctx, listingID)
		if err != nil {
			return err
		}
		if listing.LandlordID != landlordID {
			return fail.Denied("not yours")
		}
		last, err := r.lastReading(ctx, listingID, kind)
		if err != nil {
			return err
		}
		if last >= 0 && value <= last {
			return fail.Conflict("too low")
		}
		return r.addReading(ctx, row)
	})
	return row, err
}

func (s *Service) Readings(ctx context.Context, listingID, landlordID string) ([]Reading, error) {
	listing, err := s.read().listing(ctx, listingID)
	if err != nil {
		return nil, err
	}
	if listing.LandlordID != landlordID {
		return nil, fail.Denied("not yours")
	}
	return s.read().readings(ctx, listingID)
}

func (s *Service) Handlers() map[string]events.Handler {
	return map[string]events.Handler{
		contract.HoldPlaced:   s.onHold(true),
		contract.HoldReleased: s.onHold(false),
	}
}

func (s *Service) onHold(taken bool) events.Handler {
	return func(ctx context.Context, tx *sql.Tx, ev events.Event) error {
		var hold contract.Hold
		if err := ev.Decode(&hold); err != nil {
			return err
		}
		return repo{q: tx}.setTaken(ctx, hold.ListingID, taken, ev.Seq)
	}
}
