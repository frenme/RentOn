package flats

import "errors"

func (s *Store) AddReading(listingID, landlordID, kind string, value int) (Reading, error) {
	if kind != "power" && kind != "water" {
		return Reading{}, errors.New("bad kind")
	}
	if value < 0 || value > 99999 {
		return Reading{}, errors.New("bad value")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.owns(listingID, landlordID) < 0 {
		if s.listingIndex(listingID) < 0 {
			return Reading{}, errors.New("missing listing")
		}
		return Reading{}, errors.New("not yours")
	}
	last := -1
	for _, row := range s.Readings {
		if row.ListingID == listingID && row.Kind == kind && row.Value > last {
			last = row.Value
		}
	}
	if last >= 0 && value <= last {
		return Reading{}, errors.New("too low")
	}
	id, err := s.newID()
	if err != nil {
		return Reading{}, err
	}
	row := Reading{ID: id, ListingID: listingID, LandlordID: landlordID, Kind: kind, Value: value}
	s.Readings = append(s.Readings, row)
	if err = s.save(); err != nil {
		return Reading{}, err
	}
	return row, nil
}

func (s *Store) ReadingsFor(listingID, landlordID string) ([]Reading, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.owns(listingID, landlordID) < 0 {
		return nil, errors.New("not yours")
	}
	out := []Reading{}
	for _, row := range s.Readings {
		if row.ListingID == listingID {
			out = append(out, row)
		}
	}
	return out, nil
}

func (s *Store) ChangeRent(listingID, landlordID string, rent int) (PriceChange, error) {
	if rent < 1 || rent > 8000 {
		return PriceChange{}, errors.New("bad rent")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	index := s.owns(listingID, landlordID)
	if index < 0 {
		if s.listingIndex(listingID) < 0 {
			return PriceChange{}, errors.New("missing listing")
		}
		return PriceChange{}, errors.New("not yours")
	}
	if s.taken(listingID) {
		return PriceChange{}, errors.New("taken")
	}
	if s.Listings[index].Rent == rent {
		return PriceChange{}, errors.New("same rent")
	}
	id, err := s.newID()
	if err != nil {
		return PriceChange{}, err
	}
	change := PriceChange{
		ID:         id,
		ListingID:  listingID,
		LandlordID: landlordID,
		Was:        s.Listings[index].Rent,
		Now:        rent,
	}
	s.Listings[index].Rent = rent
	s.Prices = append(s.Prices, change)
	if err = s.save(); err != nil {
		return PriceChange{}, err
	}
	return change, nil
}

func (s *Store) CheckFlat(leaseID, landlordID, note string, ok bool) (Inspection, error) {
	clean, err := cleanNote(note)
	if err != nil || clean == "" {
		return Inspection{}, errors.New("bad note")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	index := s.leaseIndex(leaseID)
	if index < 0 {
		return Inspection{}, errors.New("missing lease")
	}
	lease := s.Leases[index]
	if lease.LandlordID != landlordID {
		return Inspection{}, errors.New("not yours")
	}
	if lease.Status != "active" && lease.Status != "notice" {
		return Inspection{}, errors.New("already ended")
	}
	if lease.Keys {
		return Inspection{}, errors.New("already handed")
	}
	at := s.inspectionFor(leaseID)
	if at >= 0 {
		s.Inspections[at].Note = clean
		s.Inspections[at].Ok = ok
		if err = s.save(); err != nil {
			return Inspection{}, err
		}
		return s.Inspections[at], nil
	}
	id, err := s.newID()
	if err != nil {
		return Inspection{}, err
	}
	row := Inspection{ID: id, LeaseID: leaseID, LandlordID: landlordID, Note: clean, Ok: ok}
	s.Inspections = append(s.Inspections, row)
	if err = s.save(); err != nil {
		return Inspection{}, err
	}
	return row, nil
}

func (s *Store) HandKeys(leaseID, landlordID string) (Lease, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	index := s.leaseIndex(leaseID)
	if index < 0 {
		return Lease{}, errors.New("missing lease")
	}
	if s.Leases[index].LandlordID != landlordID {
		return Lease{}, errors.New("not yours")
	}
	if s.Leases[index].Status != "active" && s.Leases[index].Status != "notice" {
		return Lease{}, errors.New("already ended")
	}
	if s.Leases[index].Keys {
		return Lease{}, errors.New("already handed")
	}
	at := s.inspectionFor(leaseID)
	if at < 0 || !s.Inspections[at].Ok {
		return Lease{}, errors.New("not ready")
	}
	s.Leases[index].Keys = true
	if err := s.save(); err != nil {
		return Lease{}, err
	}
	return s.Leases[index], nil
}

func (s *Store) Statement(landlordID string) (Statement, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.landlordIndex(landlordID) < 0 {
		return Statement{}, errors.New("missing landlord")
	}
	var out Statement
	openLease := map[string]bool{}
	for _, lease := range s.Leases {
		if lease.LandlordID != landlordID {
			continue
		}
		if lease.Status == "active" || lease.Status == "notice" {
			out.Leases++
			out.Deposit += lease.Deposit
			openLease[lease.ID] = true
		}
	}
	for _, bill := range s.Bills {
		leaseAt := s.leaseIndex(bill.LeaseID)
		if leaseAt < 0 || s.Leases[leaseAt].LandlordID != landlordID {
			continue
		}
		if bill.Paid {
			out.Collected += bill.Amount
		} else if openLease[bill.LeaseID] {
			out.Unpaid++
		}
	}
	for _, row := range s.Repairs {
		if row.LandlordID == landlordID && row.Status == "open" {
			out.Repairs++
		}
	}
	for _, row := range s.Viewings {
		if row.LandlordID == landlordID && row.Status == "asked" {
			out.Viewings++
		}
	}
	return out, nil
}
