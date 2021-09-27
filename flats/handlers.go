package flats

import (
	"encoding/json"
	"net/http"
	"strconv"
)

type App struct {
	store *Store
	root  string
}

func New(path, root string) *App {
	return &App{store: Open(path), root: root}
}

func (a *App) Listen(addr string) error {
	server := &http.Server{Addr: addr, Handler: a.Handler()}
	return server.ListenAndServe()
}

func (a *App) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/cities", a.cities)
	mux.HandleFunc("/api/board", a.board)
	mux.HandleFunc("/api/landlords", a.landlords)
	mux.HandleFunc("/api/tenants", a.tenants)
	mux.HandleFunc("/api/listings", a.listings)
	mux.HandleFunc("/api/requests", a.requests)
	mux.HandleFunc("/api/requests/decide", a.decide)
	mux.HandleFunc("/api/requests/withdraw", a.withdraw)
	a.more(mux)
	mux.Handle("/", http.FileServer(http.Dir(a.root)))
	return mux
}

func (a *App) cities(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"cities": Cities,
		"kinds":  Kinds,
		"months": Months,
	})
}

func (a *App) board(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"cities": a.store.Board()})
}

func (a *App) landlords(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	var body struct {
		Name string `json:"name"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	person, err := a.store.AddLandlord(body.Name)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, person)
}

func (a *App) tenants(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	var body struct {
		Name string `json:"name"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	person, err := a.store.AddTenant(body.Name)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, person)
}

func (a *App) listings(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		query := r.URL.Query()
		if query.Get("landlord") != "" {
			rows, err := a.store.ListingsByLandlord(query.Get("landlord"))
			if err != nil {
				writeErr(w, http.StatusBadRequest, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, map[string]interface{}{"listings": rows})
			return
		}
		city := query.Get("city")
		if city != "" && !knownCity(city) {
			writeErr(w, http.StatusBadRequest, "bad city")
			return
		}
		kind := query.Get("kind")
		if kind != "" && !knownKind(kind) {
			writeErr(w, http.StatusBadRequest, "bad kind")
			return
		}
		rooms, _ := strconv.Atoi(query.Get("rooms"))
		maxRent, _ := strconv.Atoi(query.Get("maxRent"))
		furnished := 0
		if query.Get("furnished") == "yes" {
			furnished = 1
		} else if query.Get("furnished") == "no" {
			furnished = 2
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"listings": a.store.Search(Query{
				City:      city,
				Kind:      kind,
				Rooms:     rooms,
				MaxRent:   maxRent,
				Furnished: furnished,
			}),
		})
		return
	}
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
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
	if !readJSON(w, r, &body) {
		return
	}
	listing, err := a.store.AddListing(Draft{
		LandlordID: body.LandlordID,
		Title:      body.Title,
		City:       body.City,
		Street:     body.Street,
		Kind:       body.Kind,
		About:      body.About,
		Rooms:      body.Rooms,
		Floor:      body.Floor,
		Rent:       body.Rent,
		Furnished:  body.Furnished,
	})
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, listing)
}

func (a *App) requests(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		query := r.URL.Query()
		if query.Get("tenant") != "" {
			rows, err := a.store.RequestsForTenant(query.Get("tenant"))
			if err != nil {
				writeErr(w, http.StatusBadRequest, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, map[string]interface{}{"requests": rows})
			return
		}
		if query.Get("landlord") != "" {
			rows, err := a.store.RequestsForLandlord(query.Get("landlord"))
			if err != nil {
				writeErr(w, http.StatusBadRequest, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, map[string]interface{}{"requests": rows})
			return
		}
		writeErr(w, http.StatusBadRequest, "missing tenant")
		return
	}
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	var body struct {
		TenantID  string `json:"tenantId"`
		ListingID string `json:"listingId"`
		Note      string `json:"note"`
		MoveIn    string `json:"moveIn"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	req, err := a.store.AddRequest(body.TenantID, body.ListingID, body.Note, body.MoveIn)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, req)
}

func (a *App) withdraw(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	var body struct {
		RequestID string `json:"requestId"`
		TenantID  string `json:"tenantId"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	req, err := a.store.Withdraw(body.RequestID, body.TenantID)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, req)
}

func (a *App) decide(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	var body struct {
		RequestID  string `json:"requestId"`
		LandlordID string `json:"landlordId"`
		Accept     bool   `json:"accept"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	req, err := a.store.Decide(body.RequestID, body.LandlordID, body.Accept)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, req)
}

func readJSON(w http.ResponseWriter, r *http.Request, dest interface{}) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
	if err := json.NewDecoder(r.Body).Decode(dest); err != nil {
		writeErr(w, http.StatusBadRequest, "bad json")
		return false
	}
	return true
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func writeJSON(w http.ResponseWriter, code int, value interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(value)
}
