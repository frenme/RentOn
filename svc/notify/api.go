package notify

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
	r.Get("/api/notifications", web.H(a.inbox))
	r.Post("/api/notifications/read", web.H(a.read))
}

func (a *API) inbox(w http.ResponseWriter, r *http.Request) error {
	box, err := a.svc.Inbox(r.Context(), r.URL.Query().Get("person"))
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, box)
	return nil
}

func (a *API) read(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		Person string `json:"person"`
	}
	if err := web.Decode(w, r, &body); err != nil {
		return err
	}
	n, err := a.svc.ReadAll(r.Context(), body.Person)
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, map[string]int64{"read": n})
	return nil
}
