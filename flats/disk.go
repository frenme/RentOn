package flats

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"sync"
)

type Store struct {
	mu          sync.Mutex
	path        string
	Landlords   []Landlord
	Tenants     []Tenant
	Listings    []Listing
	Requests    []Request
	Leases      []Lease
	Bills       []Bill
	Repairs     []Repair
	Viewings    []Viewing
	Readings    []Reading
	Prices      []PriceChange
	Inspections []Inspection
}

type fileData struct {
	Landlords   []Landlord    `json:"landlords"`
	Tenants     []Tenant      `json:"tenants"`
	Listings    []Listing     `json:"listings"`
	Requests    []Request     `json:"requests"`
	Leases      []Lease       `json:"leases"`
	Bills       []Bill        `json:"bills"`
	Repairs     []Repair      `json:"repairs"`
	Viewings    []Viewing     `json:"viewings"`
	Readings    []Reading     `json:"readings"`
	Prices      []PriceChange `json:"prices"`
	Inspections []Inspection  `json:"inspections"`
}

func Open(path string) *Store {
	store := &Store{
		path:        path,
		Landlords:   []Landlord{},
		Tenants:     []Tenant{},
		Listings:    []Listing{},
		Requests:    []Request{},
		Leases:      []Lease{},
		Bills:       []Bill{},
		Repairs:     []Repair{},
		Viewings:    []Viewing{},
		Readings:    []Reading{},
		Prices:      []PriceChange{},
		Inspections: []Inspection{},
	}
	buf, err := os.ReadFile(path)
	if err != nil {
		return store
	}
	var file fileData
	if json.Unmarshal(buf, &file) != nil {
		return store
	}
	if file.Landlords != nil {
		store.Landlords = file.Landlords
	}
	if file.Tenants != nil {
		store.Tenants = file.Tenants
	}
	if file.Listings != nil {
		store.Listings = file.Listings
	}
	if file.Requests != nil {
		store.Requests = file.Requests
	}
	if file.Leases != nil {
		store.Leases = file.Leases
	}
	if file.Bills != nil {
		store.Bills = file.Bills
	}
	if file.Repairs != nil {
		store.Repairs = file.Repairs
	}
	if file.Viewings != nil {
		store.Viewings = file.Viewings
	}
	if file.Readings != nil {
		store.Readings = file.Readings
	}
	if file.Prices != nil {
		store.Prices = file.Prices
	}
	if file.Inspections != nil {
		store.Inspections = file.Inspections
	}
	return store
}

func (s *Store) save() error {
	file := fileData{
		Landlords:   s.Landlords,
		Tenants:     s.Tenants,
		Listings:    s.Listings,
		Requests:    s.Requests,
		Leases:      s.Leases,
		Bills:       s.Bills,
		Repairs:     s.Repairs,
		Viewings:    s.Viewings,
		Readings:    s.Readings,
		Prices:      s.Prices,
		Inspections: s.Inspections,
	}
	buf, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(s.path), 0755); err != nil {
		return err
	}
	return os.WriteFile(s.path, append(buf, '\n'), 0644)
}

func (s *Store) newID() (string, error) {
	const letters = "abcdefghjkmnpqrstuvwxyz"
	for n := 0; n < 8; n++ {
		buf := make([]byte, 4)
		if _, err := rand.Read(buf); err != nil {
			return "", err
		}
		for i := range buf {
			buf[i] = letters[int(buf[i])%len(letters)]
		}
		id := string(buf)
		if !s.idUsed(id) {
			return id, nil
		}
	}
	return "", errors.New("busy")
}

func (s *Store) landlordIndex(id string) int {
	for i := range s.Landlords {
		if s.Landlords[i].ID == id {
			return i
		}
	}
	return -1
}

func (s *Store) tenantIndex(id string) int {
	for i := range s.Tenants {
		if s.Tenants[i].ID == id {
			return i
		}
	}
	return -1
}

func (s *Store) listingIndex(id string) int {
	for i := range s.Listings {
		if s.Listings[i].ID == id {
			return i
		}
	}
	return -1
}

func (s *Store) requestIndex(id string) int {
	for i := range s.Requests {
		if s.Requests[i].ID == id {
			return i
		}
	}
	return -1
}

func (s *Store) AddLandlord(name string) (Landlord, error) {
	clean, err := cleanName(name)
	if err != nil {
		return Landlord{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	id, err := s.newID()
	if err != nil {
		return Landlord{}, err
	}
	person := Landlord{ID: id, Name: clean}
	s.Landlords = append(s.Landlords, person)
	if err = s.save(); err != nil {
		return Landlord{}, err
	}
	return person, nil
}

func (s *Store) AddTenant(name string) (Tenant, error) {
	clean, err := cleanName(name)
	if err != nil {
		return Tenant{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	id, err := s.newID()
	if err != nil {
		return Tenant{}, err
	}
	person := Tenant{ID: id, Name: clean}
	s.Tenants = append(s.Tenants, person)
	if err = s.save(); err != nil {
		return Tenant{}, err
	}
	return person, nil
}

func (s *Store) AddListing(draft Draft) (Listing, error) {
	if !knownCity(draft.City) {
		return Listing{}, errors.New("bad city")
	}
	if !knownKind(draft.Kind) {
		return Listing{}, errors.New("bad kind")
	}
	title, err := cleanTitle(draft.Title)
	if err != nil {
		return Listing{}, err
	}
	street, err := cleanStreet(draft.Street)
	if err != nil {
		return Listing{}, err
	}
	about, err := cleanAbout(draft.About)
	if err != nil {
		return Listing{}, err
	}
	if draft.Rooms < 1 || draft.Rooms > 4 || (draft.Kind == "Studio" && draft.Rooms != 1) {
		return Listing{}, errors.New("bad rooms")
	}
	if draft.Floor < 0 || draft.Floor > 8 {
		return Listing{}, errors.New("bad floor")
	}
	if draft.Rent < 1 || draft.Rent > 8000 {
		return Listing{}, errors.New("bad rent")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	index := s.landlordIndex(draft.LandlordID)
	if index < 0 {
		return Listing{}, errors.New("missing landlord")
	}
	id, err := s.newID()
	if err != nil {
		return Listing{}, err
	}
	listing := Listing{
		ID:           id,
		LandlordID:   draft.LandlordID,
		LandlordName: s.Landlords[index].Name,
		Title:        title,
		City:         draft.City,
		Street:       street,
		Kind:         draft.Kind,
		Rooms:        draft.Rooms,
		Floor:        draft.Floor,
		Rent:         draft.Rent,
		Furnished:    draft.Furnished,
		About:        about,
	}
	s.Listings = append(s.Listings, listing)
	if err = s.save(); err != nil {
		return Listing{}, err
	}
	return listing, nil
}

func (s *Store) ListingsByLandlord(id string) ([]Listing, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.landlordIndex(id) < 0 {
		return nil, errors.New("missing landlord")
	}
	out := []Listing{}
	for _, item := range s.Listings {
		if item.LandlordID == id {
			out = append(out, s.withTaken(item))
		}
	}
	return out, nil
}

func (s *Store) Search(q Query) []Listing {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Listing{}
	for _, item := range s.Listings {
		if q.City != "" && item.City != q.City {
			continue
		}
		if q.Kind != "" && item.Kind != q.Kind {
			continue
		}
		if q.Rooms != 0 && item.Rooms != q.Rooms {
			continue
		}
		if q.MaxRent != 0 && item.Rent > q.MaxRent {
			continue
		}
		if q.Furnished == 1 && !item.Furnished {
			continue
		}
		if q.Furnished == 2 && item.Furnished {
			continue
		}
		out = append(out, s.withTaken(item))
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Rent == out[j].Rent {
			return out[i].Title < out[j].Title
		}
		return out[i].Rent < out[j].Rent
	})
	return out
}

func (s *Store) taken(id string) bool {
	for _, req := range s.Requests {
		if req.ListingID == id && req.Status == "accepted" {
			return true
		}
	}
	return false
}

func (s *Store) withTaken(item Listing) Listing {
	item.Taken = s.taken(item.ID)
	return item
}

func (s *Store) AddRequest(tenantID, listingID, note, moveIn string) (Request, error) {
	clean, err := cleanNote(note)
	if err != nil {
		return Request{}, err
	}
	if !knownMonth(moveIn) {
		return Request{}, errors.New("bad month")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	tenantAt := s.tenantIndex(tenantID)
	listingAt := s.listingIndex(listingID)
	if tenantAt < 0 {
		return Request{}, errors.New("missing tenant")
	}
	if listingAt < 0 {
		return Request{}, errors.New("missing listing")
	}
	if s.taken(listingID) {
		return Request{}, errors.New("taken")
	}
	for _, item := range s.Requests {
		if item.TenantID == tenantID && item.ListingID == listingID && item.Status == "pending" {
			return Request{}, errors.New("already asked")
		}
	}
	id, err := s.newID()
	if err != nil {
		return Request{}, err
	}
	listing := s.Listings[listingAt]
	req := Request{
		ID:         id,
		ListingID:  listing.ID,
		Title:      listing.Title,
		City:       listing.City,
		Street:     listing.Street,
		Kind:       listing.Kind,
		Rooms:      listing.Rooms,
		Floor:      listing.Floor,
		Rent:       listing.Rent,
		Furnished:  listing.Furnished,
		TenantID:   tenantID,
		TenantName: s.Tenants[tenantAt].Name,
		LandlordID: listing.LandlordID,
		Note:       clean,
		MoveIn:     moveIn,
		Status:     "pending",
	}
	s.Requests = append(s.Requests, req)
	if err = s.save(); err != nil {
		return Request{}, err
	}
	return req, nil
}

func (s *Store) RequestsForTenant(id string) ([]Request, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.tenantIndex(id) < 0 {
		return nil, errors.New("missing tenant")
	}
	out := []Request{}
	for _, item := range s.Requests {
		if item.TenantID == id {
			out = append(out, item)
		}
	}
	return out, nil
}

func (s *Store) RequestsForLandlord(id string) ([]Request, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.landlordIndex(id) < 0 {
		return nil, errors.New("missing landlord")
	}
	out := []Request{}
	for _, item := range s.Requests {
		if item.LandlordID == id {
			out = append(out, item)
		}
	}
	return out, nil
}

func (s *Store) Withdraw(requestID, tenantID string) (Request, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	index := s.requestIndex(requestID)
	if index < 0 {
		return Request{}, errors.New("missing request")
	}
	if s.tenantIndex(tenantID) < 0 || s.Requests[index].TenantID != tenantID {
		return Request{}, errors.New("not yours")
	}
	if s.Requests[index].Status != "pending" {
		return Request{}, errors.New("already decided")
	}
	s.Requests[index].Status = "withdrawn"
	if err := s.save(); err != nil {
		return Request{}, err
	}
	return s.Requests[index], nil
}

func (s *Store) Decide(requestID, landlordID string, accept bool) (Request, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	index := s.requestIndex(requestID)
	if index < 0 {
		return Request{}, errors.New("missing request")
	}
	if s.Requests[index].LandlordID != landlordID {
		return Request{}, errors.New("not yours")
	}
	if s.Requests[index].Status != "pending" {
		return Request{}, errors.New("already decided")
	}
	if accept {
		s.Requests[index].Status = "accepted"
		for i := range s.Requests {
			if i == index {
				continue
			}
			if s.Requests[i].ListingID == s.Requests[index].ListingID && s.Requests[i].Status == "pending" {
				s.Requests[i].Status = "declined"
			}
		}
	} else {
		s.Requests[index].Status = "declined"
	}
	if err := s.save(); err != nil {
		return Request{}, err
	}
	return s.Requests[index], nil
}
