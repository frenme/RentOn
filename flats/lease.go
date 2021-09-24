package flats

import "errors"

func (s *Store) OpenLease(requestID, landlordID string, months, depositMonths int) (Lease, error) {
	if months < 1 || months > 12 {
		return Lease{}, errors.New("bad months")
	}
	if depositMonths < 0 || depositMonths > 3 {
		return Lease{}, errors.New("bad deposit")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	index := s.requestIndex(requestID)
	if index < 0 {
		return Lease{}, errors.New("missing request")
	}
	req := s.Requests[index]
	if s.landlordIndex(landlordID) < 0 || req.LandlordID != landlordID {
		return Lease{}, errors.New("not yours")
	}
	if req.Status != "accepted" {
		return Lease{}, errors.New("not accepted")
	}
	for _, lease := range s.Leases {
		if lease.RequestID == requestID || (lease.ListingID == req.ListingID && lease.Status != "ended") {
			return Lease{}, errors.New("already open")
		}
	}
	id, err := s.newID()
	if err != nil {
		return Lease{}, err
	}
	lease := Lease{
		ID:         id,
		RequestID:  requestID,
		ListingID:  req.ListingID,
		TenantID:   req.TenantID,
		LandlordID: landlordID,
		Months:     months,
		Rent:       req.Rent,
		Deposit:    req.Rent * depositMonths,
		MoveIn:     req.MoveIn,
		Status:     "active",
	}
	s.Leases = append(s.Leases, lease)
	if err = s.save(); err != nil {
		return Lease{}, err
	}
	return lease, nil
}

func (s *Store) IssueBill(leaseID, landlordID, month string) (Bill, error) {
	if !knownMonth(month) {
		return Bill{}, errors.New("bad month")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	index := s.leaseIndex(leaseID)
	if index < 0 {
		return Bill{}, errors.New("missing lease")
	}
	lease := s.Leases[index]
	if lease.LandlordID != landlordID {
		return Bill{}, errors.New("not yours")
	}
	if lease.Status != "active" && lease.Status != "notice" {
		return Bill{}, errors.New("already ended")
	}
	count := 0
	for _, bill := range s.Bills {
		if bill.LeaseID == leaseID {
			count++
			if bill.Month == month {
				return Bill{}, errors.New("already billed")
			}
		}
	}
	if count >= lease.Months {
		return Bill{}, errors.New("too many")
	}
	id, err := s.newID()
	if err != nil {
		return Bill{}, err
	}
	bill := Bill{ID: id, LeaseID: leaseID, Month: month, Amount: lease.Rent}
	s.Bills = append(s.Bills, bill)
	if err = s.save(); err != nil {
		return Bill{}, err
	}
	return bill, nil
}

func (s *Store) PayBill(billID, tenantID string) (Bill, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	index := s.billIndex(billID)
	if index < 0 {
		return Bill{}, errors.New("missing bill")
	}
	leaseAt := s.leaseIndex(s.Bills[index].LeaseID)
	if leaseAt < 0 {
		return Bill{}, errors.New("missing lease")
	}
	if s.Leases[leaseAt].Status == "ended" {
		return Bill{}, errors.New("already ended")
	}
	if s.tenantIndex(tenantID) < 0 || s.Leases[leaseAt].TenantID != tenantID {
		return Bill{}, errors.New("not yours")
	}
	if s.Bills[index].Paid {
		return Bill{}, errors.New("already paid")
	}
	s.Bills[index].Paid = true
	if err := s.save(); err != nil {
		return Bill{}, err
	}
	return s.Bills[index], nil
}

func (s *Store) GiveNotice(leaseID, tenantID string) (Lease, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	index := s.leaseIndex(leaseID)
	if index < 0 {
		return Lease{}, errors.New("missing lease")
	}
	if s.tenantIndex(tenantID) < 0 || s.Leases[index].TenantID != tenantID {
		return Lease{}, errors.New("not yours")
	}
	if s.Leases[index].Status != "active" {
		return Lease{}, errors.New("not active")
	}
	s.Leases[index].Status = "notice"
	if err := s.save(); err != nil {
		return Lease{}, err
	}
	return s.Leases[index], nil
}

func (s *Store) EndLease(leaseID, landlordID string) (Lease, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	index := s.leaseIndex(leaseID)
	if index < 0 {
		return Lease{}, errors.New("missing lease")
	}
	if s.Leases[index].LandlordID != landlordID {
		return Lease{}, errors.New("not yours")
	}
	if s.Leases[index].Status != "notice" {
		return Lease{}, errors.New("no notice")
	}
	for _, bill := range s.Bills {
		if bill.LeaseID == leaseID && !bill.Paid {
			return Lease{}, errors.New("unpaid")
		}
	}
	for _, row := range s.Repairs {
		if row.ListingID == s.Leases[index].ListingID && row.Status == "open" {
			return Lease{}, errors.New("open repair")
		}
	}
	if !s.Leases[index].Keys {
		return Lease{}, errors.New("no keys")
	}
	s.Leases[index].Status = "ended"
	if err := s.save(); err != nil {
		return Lease{}, err
	}
	return s.Leases[index], nil
}

func (s *Store) LeasesFor(personID string) ([]Lease, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.landlordIndex(personID) < 0 && s.tenantIndex(personID) < 0 {
		return nil, errors.New("missing person")
	}
	out := []Lease{}
	for i := len(s.Leases) - 1; i >= 0; i-- {
		if s.Leases[i].LandlordID == personID || s.Leases[i].TenantID == personID {
			out = append(out, s.Leases[i])
		}
	}
	return out, nil
}

func (s *Store) BillsFor(leaseID, personID string) ([]Bill, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	index := s.leaseIndex(leaseID)
	if index < 0 {
		return nil, errors.New("missing lease")
	}
	lease := s.Leases[index]
	if personID != lease.LandlordID && personID != lease.TenantID {
		return nil, errors.New("not yours")
	}
	out := []Bill{}
	for _, bill := range s.Bills {
		if bill.LeaseID == leaseID {
			out = append(out, bill)
		}
	}
	return out, nil
}
