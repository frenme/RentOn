package upkeep

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"rent/kit/web"
)

type API struct {
	svc *Service
}

func NewAPI(svc *Service) *API {
	return &API{svc: svc}
}

func (a *API) Routes(r chi.Router) {
	r.Get("/api/repairs", web.H(a.repairs))
	r.Post("/api/repairs", web.H(a.askRepair))
	r.Post("/api/repairs/fix", web.H(a.fixRepair))
	r.Get("/api/viewings", web.H(a.viewings))
	r.Post("/api/viewings", web.H(a.askViewing))
	r.Post("/api/viewings/set", web.H(a.setViewing))

	r.Get("/internal/counts", web.H(a.counts))
}

func (a *API) repairs(w http.ResponseWriter, r *http.Request) error {
	rows, err := a.svc.RepairsFor(r.Context(), r.URL.Query().Get("landlord"))
	if err != nil {
		return err
	}
	web.List(w, "repairs", rows)
	return nil
}

func (a *API) askRepair(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		ListingID string `json:"listingId"`
		TenantID  string `json:"tenantId"`
		Title     string `json:"title"`
		Detail    string `json:"detail"`
	}
	if err := web.Decode(w, r, &body); err != nil {
		return err
	}
	row, err := a.svc.AskRepair(r.Context(), body.ListingID, body.TenantID, body.Title, body.Detail)
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusCreated, row)
	return nil
}

func (a *API) fixRepair(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		ID         string `json:"id"`
		LandlordID string `json:"landlordId"`
	}
	if err := web.Decode(w, r, &body); err != nil {
		return err
	}
	row, err := a.svc.FixRepair(r.Context(), body.ID, body.LandlordID)
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, row)
	return nil
}

func (a *API) viewings(w http.ResponseWriter, r *http.Request) error {
	rows, err := a.svc.ViewingsFor(r.Context(), r.URL.Query().Get("landlord"))
	if err != nil {
		return err
	}
	web.List(w, "viewings", rows)
	return nil
}

func (a *API) askViewing(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		ListingID string `json:"listingId"`
		TenantID  string `json:"tenantId"`
		Day       string `json:"day"`
		Slot      string `json:"slot"`
	}
	if err := web.Decode(w, r, &body); err != nil {
		return err
	}
	row, err := a.svc.AskViewing(r.Context(), body.ListingID, body.TenantID, body.Day, body.Slot)
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusCreated, row)
	return nil
}

func (a *API) setViewing(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		ID         string `json:"id"`
		LandlordID string `json:"landlordId"`
		Status     string `json:"status"`
	}
	if err := web.Decode(w, r, &body); err != nil {
		return err
	}
	row, err := a.svc.SetViewing(r.Context(), body.ID, body.LandlordID, body.Status)
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, row)
	return nil
}

func (a *API) counts(w http.ResponseWriter, r *http.Request) error {
	row, err := a.svc.Counts(r.Context(), r.URL.Query().Get("landlord"))
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, row)
	return nil
}
