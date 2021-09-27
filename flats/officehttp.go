package flats

import "net/http"

func (a *App) more(mux *http.ServeMux) {
	mux.HandleFunc("/api/leases/notice", a.leaseNotice)
	mux.HandleFunc("/api/leases/end", a.leaseEnd)
	mux.HandleFunc("/api/leases", a.leases)
	mux.HandleFunc("/api/bills/pay", a.billPay)
	mux.HandleFunc("/api/bills", a.bills)
	mux.HandleFunc("/api/repairs/fix", a.repairFix)
	mux.HandleFunc("/api/repairs", a.repairs)
	mux.HandleFunc("/api/viewings/set", a.viewingSet)
	mux.HandleFunc("/api/viewings", a.viewings)
	mux.HandleFunc("/api/readings", a.readings)
	mux.HandleFunc("/api/prices", a.prices)
	mux.HandleFunc("/api/checks", a.checks)
	mux.HandleFunc("/api/keys", a.keys)
	mux.HandleFunc("/api/statement", a.statement)
}

func (a *App) leases(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		rows, err := a.store.LeasesFor(r.URL.Query().Get("person"))
		if err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"leases": rows})
		return
	}
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	var body struct {
		RequestID  string `json:"requestId"`
		LandlordID string `json:"landlordId"`
		Months     int    `json:"months"`
		Deposit    int    `json:"deposit"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	lease, err := a.store.OpenLease(body.RequestID, body.LandlordID, body.Months, body.Deposit)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, lease)
}

func (a *App) leaseNotice(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	var body struct {
		LeaseID  string `json:"leaseId"`
		TenantID string `json:"tenantId"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	lease, err := a.store.GiveNotice(body.LeaseID, body.TenantID)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, lease)
}

func (a *App) leaseEnd(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	var body struct {
		LeaseID    string `json:"leaseId"`
		LandlordID string `json:"landlordId"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	lease, err := a.store.EndLease(body.LeaseID, body.LandlordID)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, lease)
}

func (a *App) bills(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		rows, err := a.store.BillsFor(r.URL.Query().Get("lease"), r.URL.Query().Get("person"))
		if err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"bills": rows})
		return
	}
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	var body struct {
		LeaseID    string `json:"leaseId"`
		LandlordID string `json:"landlordId"`
		Month      string `json:"month"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	bill, err := a.store.IssueBill(body.LeaseID, body.LandlordID, body.Month)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, bill)
}

func (a *App) billPay(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	var body struct {
		BillID   string `json:"billId"`
		TenantID string `json:"tenantId"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	bill, err := a.store.PayBill(body.BillID, body.TenantID)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, bill)
}

func (a *App) repairs(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		rows, err := a.store.RepairsFor(r.URL.Query().Get("landlord"))
		if err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"repairs": rows})
		return
	}
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	var body struct {
		ListingID string `json:"listingId"`
		TenantID  string `json:"tenantId"`
		Title     string `json:"title"`
		Detail    string `json:"detail"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	row, err := a.store.AskRepair(body.ListingID, body.TenantID, body.Title, body.Detail)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, row)
}

func (a *App) repairFix(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	var body struct {
		ID         string `json:"id"`
		LandlordID string `json:"landlordId"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	row, err := a.store.FixRepair(body.ID, body.LandlordID)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, row)
}

func (a *App) viewings(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		rows, err := a.store.ViewingsFor(r.URL.Query().Get("landlord"))
		if err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"viewings": rows})
		return
	}
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	var body struct {
		ListingID string `json:"listingId"`
		TenantID  string `json:"tenantId"`
		Day       string `json:"day"`
		Slot      string `json:"slot"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	row, err := a.store.AskViewing(body.ListingID, body.TenantID, body.Day, body.Slot)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, row)
}

func (a *App) viewingSet(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	var body struct {
		ID         string `json:"id"`
		LandlordID string `json:"landlordId"`
		Status     string `json:"status"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	row, err := a.store.SetViewing(body.ID, body.LandlordID, body.Status)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, row)
}

func (a *App) readings(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		rows, err := a.store.ReadingsFor(r.URL.Query().Get("listing"), r.URL.Query().Get("landlord"))
		if err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"readings": rows})
		return
	}
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	var body struct {
		ListingID  string `json:"listingId"`
		LandlordID string `json:"landlordId"`
		Kind       string `json:"kind"`
		Value      int    `json:"value"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	row, err := a.store.AddReading(body.ListingID, body.LandlordID, body.Kind, body.Value)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, row)
}

func (a *App) prices(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	var body struct {
		ListingID  string `json:"listingId"`
		LandlordID string `json:"landlordId"`
		Rent       int    `json:"rent"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	row, err := a.store.ChangeRent(body.ListingID, body.LandlordID, body.Rent)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, row)
}

func (a *App) checks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	var body struct {
		LeaseID    string `json:"leaseId"`
		LandlordID string `json:"landlordId"`
		Note       string `json:"note"`
		Ok         bool   `json:"ok"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	row, err := a.store.CheckFlat(body.LeaseID, body.LandlordID, body.Note, body.Ok)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, row)
}

func (a *App) keys(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	var body struct {
		LeaseID    string `json:"leaseId"`
		LandlordID string `json:"landlordId"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	lease, err := a.store.HandKeys(body.LeaseID, body.LandlordID)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, lease)
}

func (a *App) statement(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "bad method")
		return
	}
	row, err := a.store.Statement(r.URL.Query().Get("landlord"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, row)
}
