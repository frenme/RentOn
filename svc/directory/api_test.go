package directory

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"rent/kit/logx"
	"rent/kit/web"
)

func serve(t *testing.T) http.Handler {
	t.Helper()
	svc, _ := newService(t)
	router := web.NewRouter(web.Options{Service: "directory", Log: logx.Nop(), Reg: web.NewRegistry()})
	NewAPI(svc).Routes(router)
	return router
}

func call(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestAPIShapesAndStatuses(t *testing.T) {
	h := serve(t)
	if rec := call(h, "GET", "/api/cities", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"months":["September"`) {
		t.Fatal(rec.Code, rec.Body)
	}
	rec := call(h, "POST", "/api/landlords", `{"name":"Ada"}`)
	if rec.Code != http.StatusCreated || !strings.Contains(rec.Body.String(), `"name":"Ada"`) {
		t.Fatal(rec.Code, rec.Body)
	}
	if rec = call(h, "POST", "/api/landlords", `{"name":`); rec.Code != 400 || !strings.Contains(rec.Body.String(), `{"error":"bad json"}`) {
		t.Fatal(rec.Code, rec.Body)
	}
	if rec = call(h, "POST", "/api/landlords", `{"name":"x"} {}`); rec.Code != 400 {
		t.Fatal("trailing data", rec.Code)
	}
	if rec = call(h, "GET", "/api/listings?landlord=ld_none", ""); rec.Code != 404 || !strings.Contains(rec.Body.String(), "missing landlord") {
		t.Fatal(rec.Code, rec.Body)
	}
	if rec = call(h, "GET", "/api/listings?city=Athens", ""); rec.Code != 400 {
		t.Fatal(rec.Code, rec.Body)
	}
	if rec = call(h, "GET", "/api/listings", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"listings":[]`) {
		t.Fatal(rec.Code, rec.Body)
	}
	if rec = call(h, "GET", "/api/board", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"city":"Nicosia"`) {
		t.Fatal(rec.Code, rec.Body)
	}
	if rec = call(h, "DELETE", "/api/landlords", ""); rec.Code != 405 {
		t.Fatal(rec.Code)
	}
	if rec = call(h, "GET", "/internal/people/ld_none", ""); rec.Code != 404 {
		t.Fatal(rec.Code)
	}
	if rec = call(h, "GET", "/readyz", ""); rec.Code != 200 {
		t.Fatal(rec.Code)
	}
}
