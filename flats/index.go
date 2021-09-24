package flats

func (s *Store) idUsed(id string) bool {
	return s.landlordIndex(id) >= 0 || s.tenantIndex(id) >= 0 || s.listingIndex(id) >= 0 ||
		s.requestIndex(id) >= 0 || s.leaseIndex(id) >= 0 || s.billIndex(id) >= 0 ||
		s.repairIndex(id) >= 0 || s.viewingIndex(id) >= 0 || s.readingIndex(id) >= 0 ||
		s.priceIndex(id) >= 0 || s.inspectionIndex(id) >= 0
}

func (s *Store) leaseIndex(id string) int {
	for i := range s.Leases {
		if s.Leases[i].ID == id {
			return i
		}
	}
	return -1
}

func (s *Store) billIndex(id string) int {
	for i := range s.Bills {
		if s.Bills[i].ID == id {
			return i
		}
	}
	return -1
}

func (s *Store) repairIndex(id string) int {
	for i := range s.Repairs {
		if s.Repairs[i].ID == id {
			return i
		}
	}
	return -1
}

func (s *Store) viewingIndex(id string) int {
	for i := range s.Viewings {
		if s.Viewings[i].ID == id {
			return i
		}
	}
	return -1
}

func (s *Store) readingIndex(id string) int {
	for i := range s.Readings {
		if s.Readings[i].ID == id {
			return i
		}
	}
	return -1
}

func (s *Store) priceIndex(id string) int {
	for i := range s.Prices {
		if s.Prices[i].ID == id {
			return i
		}
	}
	return -1
}

func (s *Store) inspectionIndex(id string) int {
	for i := range s.Inspections {
		if s.Inspections[i].ID == id {
			return i
		}
	}
	return -1
}

func (s *Store) inspectionFor(leaseID string) int {
	for i := range s.Inspections {
		if s.Inspections[i].LeaseID == leaseID {
			return i
		}
	}
	return -1
}

func (s *Store) tenantHolds(tenantID, listingID string) bool {
	for _, lease := range s.Leases {
		if lease.TenantID == tenantID && lease.ListingID == listingID && lease.Status != "ended" {
			return true
		}
	}
	for _, req := range s.Requests {
		if req.TenantID == tenantID && req.ListingID == listingID && req.Status == "accepted" {
			return true
		}
	}
	return false
}

func (s *Store) owns(listingID, landlordID string) int {
	index := s.listingIndex(listingID)
	if index < 0 || s.Listings[index].LandlordID != landlordID {
		return -1
	}
	return index
}
