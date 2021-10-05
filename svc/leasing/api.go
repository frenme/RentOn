package leasing

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"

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
	r.Get("/api/requests", web.H(a.requests))
	r.Post("/api/requests", web.H(a.addRequest))
	r.Post("/api/requests/decide", web.H(a.decide))
	r.Post("/api/requests/withdraw", web.H(a.withdraw))
	r.Get("/api/leases", web.H(a.leases))
	r.Post("/api/leases", web.H(a.openLease))
	r.Post("/api/leases/notice", web.H(a.notice))
	r.Post("/api/leases/end", web.H(a.end))
	r.Get("/api/bills", web.H(a.bills))
	r.Post("/api/bills", web.H(a.issueBill))
	r.Post("/api/bills/pay", web.H(a.pay))
	r.Post("/api/checks", web.H(a.check))
	r.Post("/api/keys", web.H(a.keys))

	r.Get("/internal/statement", web.H(a.statement))
}

func reply(w http.ResponseWriter, value interface{}, err error) error {
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, value)
	return nil
}

func (a *API) requests(w http.ResponseWriter, r *http.Request) error {
	query := r.URL.Query()
	var rows []Request
	var err error
	switch {
	case query.Get("tenant") != "":
		rows, err = a.svc.RequestsForTenant(r.Context(), query.Get("tenant"))
	case query.Get("landlord") != "":
		rows, err = a.svc.RequestsForLandlord(r.Context(), query.Get("landlord"))
	default:
		return fail.Invalid("missing tenant")
	}
	if err != nil {
		return err
	}
	web.List(w, "requests", rows)
	return nil
}

func (a *API) addRequest(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		TenantID  string `json:"tenantId"`
		ListingID string `json:"listingId"`
		Note      string `json:"note"`
		MoveIn    string `json:"moveIn"`
	}
	if err := web.Decode(w, r, &body); err != nil {
		return err
	}
	req, err := a.svc.AddRequest(r.Context(), body.TenantID, body.ListingID, body.Note, body.MoveIn)
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusCreated, req)
	return nil
}

func (a *API) decide(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		RequestID  string `json:"requestId"`
		LandlordID string `json:"landlordId"`
		Accept     bool   `json:"accept"`
	}
	if err := web.Decode(w, r, &body); err != nil {
		return err
	}
	req, err := a.svc.Decide(r.Context(), body.RequestID, body.LandlordID, body.Accept)
	return reply(w, req, err)
}

func (a *API) withdraw(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		RequestID string `json:"requestId"`
		TenantID  string `json:"tenantId"`
	}
	if err := web.Decode(w, r, &body); err != nil {
		return err
	}
	req, err := a.svc.Withdraw(r.Context(), body.RequestID, body.TenantID)
	return reply(w, req, err)
}

func (a *API) leases(w http.ResponseWriter, r *http.Request) error {
	rows, err := a.svc.LeasesFor(r.Context(), r.URL.Query().Get("person"))
	if err != nil {
		return err
	}
	web.List(w, "leases", rows)
	return nil
}

func (a *API) openLease(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		RequestID  string `json:"requestId"`
		LandlordID string `json:"landlordId"`
		Months     int    `json:"months"`
		Deposit    int    `json:"deposit"`
	}
	if err := web.Decode(w, r, &body); err != nil {
		return err
	}
	lease, err := a.svc.OpenLease(r.Context(), body.RequestID, body.LandlordID, body.Months, body.Deposit)
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusCreated, lease)
	return nil
}

func (a *API) leaseAction(w http.ResponseWriter, r *http.Request, run func(ctx context.Context, leaseID, personID string) (Lease, error), personKey string) error {
	var body map[string]string
	if err := web.Decode(w, r, &body); err != nil {
		return err
	}
	lease, err := run(r.Context(), body["leaseId"], body[personKey])
	return reply(w, lease, err)
}

func (a *API) notice(w http.ResponseWriter, r *http.Request) error {
	return a.leaseAction(w, r, a.svc.GiveNotice, "tenantId")
}

func (a *API) end(w http.ResponseWriter, r *http.Request) error {
	return a.leaseAction(w, r, a.svc.EndLease, "landlordId")
}

func (a *API) keys(w http.ResponseWriter, r *http.Request) error {
	return a.leaseAction(w, r, a.svc.HandKeys, "landlordId")
}

func (a *API) bills(w http.ResponseWriter, r *http.Request) error {
	rows, err := a.svc.BillsFor(r.Context(), r.URL.Query().Get("lease"), r.URL.Query().Get("person"))
	if err != nil {
		return err
	}
	web.List(w, "bills", rows)
	return nil
}

func (a *API) issueBill(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		LeaseID    string `json:"leaseId"`
		LandlordID string `json:"landlordId"`
		Month      string `json:"month"`
	}
	if err := web.Decode(w, r, &body); err != nil {
		return err
	}
	bill, err := a.svc.IssueBill(r.Context(), body.LeaseID, body.LandlordID, body.Month)
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusCreated, bill)
	return nil
}

func (a *API) pay(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		BillID   string `json:"billId"`
		TenantID string `json:"tenantId"`
	}
	if err := web.Decode(w, r, &body); err != nil {
		return err
	}
	bill, err := a.svc.PayBill(r.Context(), body.BillID, body.TenantID)
	return reply(w, bill, err)
}

func (a *API) check(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		LeaseID    string `json:"leaseId"`
		LandlordID string `json:"landlordId"`
		Note       string `json:"note"`
		Ok         bool   `json:"ok"`
	}
	if err := web.Decode(w, r, &body); err != nil {
		return err
	}
	row, err := a.svc.CheckFlat(r.Context(), body.LeaseID, body.LandlordID, body.Note, body.Ok)
	return reply(w, row, err)
}

func (a *API) statement(w http.ResponseWriter, r *http.Request) error {
	row, err := a.svc.Statement(r.Context(), r.URL.Query().Get("landlord"))
	return reply(w, row, err)
}
