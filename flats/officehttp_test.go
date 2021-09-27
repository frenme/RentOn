package flats

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func postOffice(t *testing.T, app *App, path, raw string) (int, map[string]interface{}) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(raw))
	rec := httptest.NewRecorder()
	app.Handler().ServeHTTP(rec, req)
	var body map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err, rec.Body.String())
	}
	return rec.Code, body
}

func TestOfficeRoutes(t *testing.T) {
	dir := t.TempDir()
	app := New(filepath.Join(dir, "flats.json"), dir)
	code, landlord := postOffice(t, app, "/api/landlords", `{"name":"Ada"}`)
	if code != 200 {
		t.Fatal(landlord)
	}
	code, tenant := postOffice(t, app, "/api/tenants", `{"name":"Bob"}`)
	if code != 200 {
		t.Fatal(tenant)
	}
	code, listing := postOffice(t, app, "/api/listings", `{"landlordId":"`+landlord["id"].(string)+`","title":"Sea view","city":"Limassol","street":"Germasogeia","kind":"Flat","rooms":2,"floor":2,"rent":900,"furnished":true}`)
	if code != 200 {
		t.Fatal(listing)
	}
	code, reqRow := postOffice(t, app, "/api/requests", `{"tenantId":"`+tenant["id"].(string)+`","listingId":"`+listing["id"].(string)+`","note":"for autumn","moveIn":"September"}`)
	if code != 200 {
		t.Fatal(reqRow)
	}
	code, early := postOffice(t, app, "/api/leases", `{"requestId":"`+reqRow["id"].(string)+`","landlordId":"`+landlord["id"].(string)+`","months":6,"deposit":1}`)
	if code != 400 || early["error"] != "not accepted" {
		t.Fatal(code, early)
	}
	code, decided := postOffice(t, app, "/api/requests/decide", `{"requestId":"`+reqRow["id"].(string)+`","landlordId":"`+landlord["id"].(string)+`","accept":true}`)
	if code != 200 || decided["status"] != "accepted" {
		t.Fatal(code, decided)
	}
	code, lease := postOffice(t, app, "/api/leases", `{"requestId":"`+reqRow["id"].(string)+`","landlordId":"`+landlord["id"].(string)+`","months":6,"deposit":2}`)
	if code != 200 || lease["deposit"].(float64) != 1800 {
		t.Fatal(code, lease)
	}
	code, viewing := postOffice(t, app, "/api/viewings", `{"listingId":"`+listing["id"].(string)+`","tenantId":"`+tenant["id"].(string)+`","day":"Monday","slot":"10"}`)
	if code != 400 || viewing["error"] != "taken" {
		t.Fatal(code, viewing)
	}
	got := httptest.NewRecorder()
	app.Handler().ServeHTTP(got, httptest.NewRequest(http.MethodGet, "/api/statement?landlord="+landlord["id"].(string), nil))
	if got.Code != 200 || !strings.Contains(got.Body.String(), `"leases":1`) {
		t.Fatal(got.Code, got.Body.String())
	}
}
