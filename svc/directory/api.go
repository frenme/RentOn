package directory

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"rent/domain"
	"rent/kit/fail"
	"rent/kit/web"
)

type API struct {
	svc *Service
}

func NewAPI(svc *Service) *API {
	return &API{svc: svc}
}

func (a *API) Routes(r chi.Router) {
	r.Get("/api/cities", a.cities)
	r.Get("/api/board", web.H(a.board))
	r.Post("/api/landlords", web.H(a.addLandlord))
	r.Post("/api/tenants", web.H(a.addTenant))
	r.Get("/api/listings", web.H(a.listings))
	r.Post("/api/listings", web.H(a.addListing))
	r.Get("/api/readings", web.H(a.readings))
	r.Post("/api/readings", web.H(a.addReading))
	r.Post("/api/prices", web.H(a.prices))

	r.Get("/internal/landlords/{id}", web.H(a.landlord))
	r.Get("/internal/tenants/{id}", web.H(a.tenant))
	r.Get("/internal/people/{id}", web.H(a.person))
	r.Get("/internal/listings/{id}", web.H(a.listing))
}

func (a *API) cities(w http.ResponseWriter, r *http.Request) {
	web.JSON(w, http.StatusOK, map[string]interface{}{
		"cities": domain.Cities,
		"kinds":  domain.Kinds,
		"months": domain.Months,
	})
}

func (a *API) board(w http.ResponseWriter, r *http.Request) error {
	rows, err := a.svc.Board(r.Context())
	if err != nil {
		return err
	}
	web.List(w, "cities", rows)
	return nil
}

type nameBody struct {
	Name string `json:"name"`
}

func (a *API) addLandlord(w http.ResponseWriter, r *http.Request) error {
	var body nameBody
	if err := web.Decode(w, r, &body); err != nil {
		return err
	}
	person, err := a.svc.AddLandlord(r.Context(), body.Name)
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusCreated, person)
	return nil
}

func (a *API) addTenant(w http.ResponseWriter, r *http.Request) error {
	var body nameBody
	if err := web.Decode(w, r, &body); err != nil {
		return err
	}
	person, err := a.svc.AddTenant(r.Context(), body.Name)
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusCreated, person)
	return nil
}

func (a *API) listings(w http.ResponseWriter, r *http.Request) error {
	query := r.URL.Query()
	if landlord := query.Get("landlord"); landlord != "" {
		rows, err := a.svc.ListingsByLandlord(r.Context(), landlord)
		if err != nil {
			return err
		}
		web.List(w, "listings", rows)
		return nil
	}
	city := query.Get("city")
	if city != "" && !domain.Known(domain.Cities, city) {
		return fail.Invalid("bad city")
	}
	kind := query.Get("kind")
	if kind != "" && !domain.Known(domain.Kinds, kind) {
		return fail.Invalid("bad kind")
	}
	rooms, _ := strconv.Atoi(query.Get("rooms"))
	maxRent, _ := strconv.Atoi(query.Get("maxRent"))
	furnished := 0
	switch query.Get("furnished") {
	case "yes":
		furnished = 1
	case "no":
		furnished = 2
	}
	rows, err := a.svc.Search(r.Context(), Query{City: city, Kind: kind, Rooms: rooms, MaxRent: maxRent, Furnished: furnished})
	if err != nil {
		return err
	}
	web.List(w, "listings", rows)
	return nil
}

func (a *API) addListing(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		LandlordID string `json:"landlordId"`
		Title      string `json:"title"`
		City       string `json:"city"`
		Street     string `json:"street"`
		Kind       string `json:"kind"`
		About      string `json:"about"`
		Rooms      int    `json:"rooms"`
		Floor      int    `json:"floor"`
		Rent       int    `json:"rent"`
		Furnished  bool   `json:"furnished"`
	}
	if err := web.Decode(w, r, &body); err != nil {
		return err
	}
	listing, err := a.svc.AddListing(r.Context(), Draft{
		LandlordID: body.LandlordID, Title: body.Title, City: body.City, Street: body.Street, Kind: body.Kind,
		About: body.About, Rooms: body.Rooms, Floor: body.Floor, Rent: body.Rent, Furnished: body.Furnished,
	})
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusCreated, listing)
	return nil
}

func (a *API) readings(w http.ResponseWriter, r *http.Request) error {
	rows, err := a.svc.Readings(r.Context(), r.URL.Query().Get("listing"), r.URL.Query().Get("landlord"))
	if err != nil {
		return err
	}
	web.List(w, "readings", rows)
	return nil
}

func (a *API) addReading(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		ListingID  string `json:"listingId"`
		LandlordID string `json:"landlordId"`
		Kind       string `json:"kind"`
		Value      int    `json:"value"`
	}
	if err := web.Decode(w, r, &body); err != nil {
		return err
	}
	row, err := a.svc.AddReading(r.Context(), body.ListingID, body.LandlordID, body.Kind, body.Value)
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusCreated, row)
	return nil
}

func (a *API) prices(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		ListingID  string `json:"listingId"`
		LandlordID string `json:"landlordId"`
		Rent       int    `json:"rent"`
	}
	if err := web.Decode(w, r, &body); err != nil {
		return err
	}
	row, err := a.svc.ChangeRent(r.Context(), body.ListingID, body.LandlordID, body.Rent)
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, row)
	return nil
}

func (a *API) landlord(w http.ResponseWriter, r *http.Request) error {
	person, err := a.svc.Landlord(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, person)
	return nil
}

func (a *API) tenant(w http.ResponseWriter, r *http.Request) error {
	person, err := a.svc.Tenant(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, person)
	return nil
}

func (a *API) person(w http.ResponseWriter, r *http.Request) error {
	person, err := a.svc.Person(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, person)
	return nil
}

func (a *API) listing(w http.ResponseWriter, r *http.Request) error {
	listing, err := a.svc.Listing(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, listing)
	return nil
}
