package flats

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

type Store struct {
	mu        sync.Mutex
	path      string
	Landlords []Landlord
	Tenants   []Tenant
	Listings  []Listing
	Requests  []Request
}

type fileData struct {
	Landlords []Landlord `json:"landlords"`
	Tenants   []Tenant   `json:"tenants"`
	Listings  []Listing  `json:"listings"`
	Requests  []Request  `json:"requests"`
}

func Open(path string) *Store {
	store := &Store{
		path:      path,
		Landlords: []Landlord{},
		Tenants:   []Tenant{},
		Listings:  []Listing{},
		Requests:  []Request{},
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
	return store
}

func (s *Store) save() error {
	file := fileData{
		Landlords: s.Landlords,
		Tenants:   s.Tenants,
		Listings:  s.Listings,
		Requests:  s.Requests,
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
		if s.landlordIndex(id) < 0 && s.tenantIndex(id) < 0 && s.listingIndex(id) < 0 && s.requestIndex(id) < 0 {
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

func (s *Store) AddListing(landlordID, title, city, street string, rooms, rent int) (Listing, error) {
	if !knownCity(city) {
		return Listing{}, errors.New("bad city")
	}
	cleanTitleText, err := cleanTitle(title)
	if err != nil {
		return Listing{}, err
	}
	street, err = cleanStreet(street)
	if err != nil {
		return Listing{}, err
	}
	if rooms < 1 || rooms > 4 {
		return Listing{}, errors.New("bad rooms")
	}
	if rent < 1 {
		return Listing{}, errors.New("bad rent")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	index := s.landlordIndex(landlordID)
	if index < 0 {
		return Listing{}, errors.New("missing landlord")
	}
	id, err := s.newID()
	if err != nil {
		return Listing{}, err
	}
	listing := Listing{
		ID:           id,
		LandlordID:   landlordID,
		LandlordName: s.Landlords[index].Name,
		Title:        cleanTitleText,
		City:         city,
		Street:       street,
		Rooms:        rooms,
		Rent:         rent,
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
			out = append(out, item)
		}
	}
	return out, nil
}

func (s *Store) Search(city string, rooms, maxRent int) []Listing {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Listing{}
	for _, item := range s.Listings {
		if city != "" && item.City != city {
			continue
		}
		if rooms != 0 && item.Rooms != rooms {
			continue
		}
		if maxRent != 0 && item.Rent > maxRent {
			continue
		}
		out = append(out, item)
	}
	return out
}

func (s *Store) AddRequest(tenantID, listingID, note string) (Request, error) {
	clean, err := cleanNote(note)
	if err != nil {
		return Request{}, err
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
		Rooms:      listing.Rooms,
		Rent:       listing.Rent,
		TenantID:   tenantID,
		TenantName: s.Tenants[tenantAt].Name,
		LandlordID: listing.LandlordID,
		Note:       clean,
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
	} else {
		s.Requests[index].Status = "declined"
	}
	if err := s.save(); err != nil {
		return Request{}, err
	}
	return s.Requests[index], nil
}
