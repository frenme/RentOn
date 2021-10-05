package leasing

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"rent/kit/logx"
	"rent/kit/web"
)

func TestAPIFlow(t *testing.T) {
	w := newWorld(t)
	router := web.NewRouter(web.Options{Service: "leasing", Log: logx.Nop(), Reg: web.NewRegistry()})
	NewAPI(w.svc).Routes(router)
	call := func(method, path, body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
		return rec
	}
	if rec := call("GET", "/api/requests", ""); rec.Code != 400 || !strings.Contains(rec.Body.String(), "missing tenant") {
		t.Fatal(rec.Code, rec.Body)
	}
	rec := call("POST", "/api/requests", `{"tenantId":"tn_bob","listingId":"ls_1","note":"hi","moveIn":"September"}`)
	if rec.Code != http.StatusCreated || !strings.Contains(rec.Body.String(), `"status":"pending"`) {
		t.Fatal(rec.Code, rec.Body)
	}
	if rec = call("POST", "/api/requests", `{"tenantId":"tn_bob","listingId":"ls_1","moveIn":"September"}`); rec.Code != 409 {
		t.Fatal(rec.Code, rec.Body)
	}
	if rec = call("GET", "/api/requests?landlord=ld_ada", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"requests":[{`) {
		t.Fatal(rec.Code, rec.Body)
	}
	if rec = call("POST", "/api/requests/decide", `{"requestId":"rq_none","landlordId":"ld_ada","accept":true}`); rec.Code != 404 {
		t.Fatal(rec.Code, rec.Body)
	}
	if rec = call("POST", "/api/leases/notice", `{"leaseId":"le_x","tenantId":"tn_bob"}`); rec.Code != 404 {
		t.Fatal(rec.Code, rec.Body)
	}
	if rec = call("POST", "/api/leases/end", `[]`); rec.Code != 400 {
		t.Fatal(rec.Code, rec.Body)
	}
	if rec = call("GET", "/internal/statement?landlord=ld_ada", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"collected":0`) {
		t.Fatal(rec.Code, rec.Body)
	}
	if rec = call("GET", "/api/statement?landlord=ld_ada", ""); rec.Code != 404 {
		t.Fatal("the public statement lives at the edge", rec.Code)
	}
}
