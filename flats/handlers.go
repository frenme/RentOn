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
	mux.HandleFunc("/api/landlords", a.landlords)
	mux.HandleFunc("/api/tenants", a.tenants)
	mux.HandleFunc("/api/listings", a.listings)
	mux.Handle("/", http.FileServer(http.Dir(a.root)))
	return mux
}

func (a *App) cities(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"cities": Cities})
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
		rooms, _ := strconv.Atoi(query.Get("rooms"))
		maxRent, _ := strconv.Atoi(query.Get("maxRent"))
		writeJSON(w, http.StatusOK, map[string]interface{}{"listings": a.store.Search(city, rooms, maxRent)})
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
		Rooms      int    `json:"rooms"`
		Rent       int    `json:"rent"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	listing, err := a.store.AddListing(body.LandlordID, body.Title, body.City, body.Street, body.Rooms, body.Rent)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, listing)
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
