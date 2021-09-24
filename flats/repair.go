package flats

import "errors"

func (s *Store) AskRepair(listingID, tenantID, title, detail string) (Repair, error) {
	cleanTitle, err := cleanTitle(title)
	if err != nil {
		return Repair{}, err
	}
	cleanDetail, err := cleanNote(detail)
	if err != nil || cleanDetail == "" {
		return Repair{}, errors.New("bad detail")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.tenantIndex(tenantID) < 0 {
		return Repair{}, errors.New("missing tenant")
	}
	listingAt := s.listingIndex(listingID)
	if listingAt < 0 {
		return Repair{}, errors.New("missing listing")
	}
	if !s.tenantHolds(tenantID, listingID) {
		return Repair{}, errors.New("not yours")
	}
	for _, row := range s.Repairs {
		if row.ListingID == listingID && row.TenantID == tenantID && row.Status == "open" {
			return Repair{}, errors.New("already open")
		}
	}
	id, err := s.newID()
	if err != nil {
		return Repair{}, err
	}
	row := Repair{
		ID:         id,
		ListingID:  listingID,
		TenantID:   tenantID,
		LandlordID: s.Listings[listingAt].LandlordID,
		Title:      cleanTitle,
		Detail:     cleanDetail,
		Status:     "open",
	}
	s.Repairs = append(s.Repairs, row)
	if err = s.save(); err != nil {
		return Repair{}, err
	}
	return row, nil
}

func (s *Store) FixRepair(id, landlordID string) (Repair, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	index := s.repairIndex(id)
	if index < 0 {
		return Repair{}, errors.New("missing repair")
	}
	if s.Repairs[index].LandlordID != landlordID {
		return Repair{}, errors.New("not yours")
	}
	if s.Repairs[index].Status != "open" {
		return Repair{}, errors.New("not open")
	}
	s.Repairs[index].Status = "fixed"
	if err := s.save(); err != nil {
		return Repair{}, err
	}
	return s.Repairs[index], nil
}

func (s *Store) RepairsFor(landlordID string) ([]Repair, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.landlordIndex(landlordID) < 0 {
		return nil, errors.New("missing landlord")
	}
	out := []Repair{}
	for i := len(s.Repairs) - 1; i >= 0; i-- {
		if s.Repairs[i].LandlordID == landlordID {
			out = append(out, s.Repairs[i])
		}
	}
	return out, nil
}

func knownDay(day string) bool {
	return known([]string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}, day)
}

func knownSlot(slot string) bool {
	return known([]string{"10", "12", "14", "16", "18"}, slot)
}

func (s *Store) AskViewing(listingID, tenantID, day, slot string) (Viewing, error) {
	if !knownDay(day) {
		return Viewing{}, errors.New("bad day")
	}
	if !knownSlot(slot) {
		return Viewing{}, errors.New("bad slot")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.tenantIndex(tenantID) < 0 {
		return Viewing{}, errors.New("missing tenant")
	}
	listingAt := s.listingIndex(listingID)
	if listingAt < 0 {
		return Viewing{}, errors.New("missing listing")
	}
	if s.taken(listingID) {
		return Viewing{}, errors.New("taken")
	}
	for _, row := range s.Viewings {
		if row.ListingID == listingID && row.TenantID == tenantID && (row.Status == "asked" || row.Status == "set") {
			return Viewing{}, errors.New("already asked")
		}
		if row.ListingID == listingID && row.Day == day && row.Slot == slot && (row.Status == "asked" || row.Status == "set") {
			return Viewing{}, errors.New("slot taken")
		}
	}
	id, err := s.newID()
	if err != nil {
		return Viewing{}, err
	}
	row := Viewing{
		ID:         id,
		ListingID:  listingID,
		TenantID:   tenantID,
		LandlordID: s.Listings[listingAt].LandlordID,
		Day:        day,
		Slot:       slot,
		Status:     "asked",
	}
	s.Viewings = append(s.Viewings, row)
	if err = s.save(); err != nil {
		return Viewing{}, err
	}
	return row, nil
}

func (s *Store) SetViewing(id, landlordID, status string) (Viewing, error) {
	if status != "set" && status != "missed" {
		return Viewing{}, errors.New("bad status")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	index := s.viewingIndex(id)
	if index < 0 {
		return Viewing{}, errors.New("missing viewing")
	}
	if s.Viewings[index].LandlordID != landlordID {
		return Viewing{}, errors.New("not yours")
	}
	if s.Viewings[index].Status != "asked" {
		return Viewing{}, errors.New("not asked")
	}
	s.Viewings[index].Status = status
	if err := s.save(); err != nil {
		return Viewing{}, err
	}
	return s.Viewings[index], nil
}

func (s *Store) ViewingsFor(landlordID string) ([]Viewing, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.landlordIndex(landlordID) < 0 {
		return nil, errors.New("missing landlord")
	}
	out := []Viewing{}
	for i := len(s.Viewings) - 1; i >= 0; i-- {
		if s.Viewings[i].LandlordID == landlordID {
			out = append(out, s.Viewings[i])
		}
	}
	return out, nil
}
