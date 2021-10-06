package notify

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/rs/zerolog"

	"rent/contract"
	"rent/kit/events"
	"rent/kit/logx"
	"rent/kit/testkit"
	"rent/kit/web"
)

func raw(t *testing.T, v interface{}) json.RawMessage {
	t.Helper()
	body, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func TestWhoGetsWhat(t *testing.T) {
	cases := []struct {
		name   string
		data   interface{}
		person string
		text   string
	}{
		{contract.RequestCreated, contract.Request{LandlordID: "ld_a", TenantName: "Bob", Title: "Sea view"}, "ld_a", "New request from Bob for Sea view"},
		{contract.RequestDecided, contract.Request{TenantID: "tn_b", Title: "Sea view", Status: "accepted"}, "tn_b", "Your request for Sea view was accepted"},
		{contract.RequestDecided, contract.Request{TenantID: "tn_b", LandlordID: "ld_a", TenantName: "Bob", Title: "Sea view", Status: "withdrawn"}, "ld_a", "Bob withdrew the request for Sea view"},
		{contract.LeaseOpened, contract.Lease{TenantID: "tn_b", Title: "Sea view", Months: 6}, "tn_b", "The lease for Sea view is open for 6 months"},
		{contract.LeaseNoticed, contract.Lease{LandlordID: "ld_a", Title: "Sea view"}, "ld_a", "The tenant gave notice for Sea view"},
		{contract.BillIssued, contract.Bill{TenantID: "tn_b", Month: "October", Amount: 900, Title: "Sea view"}, "tn_b", "New bill for October: 900 EUR for Sea view"},
		{contract.BillPaid, contract.Bill{LandlordID: "ld_a", Month: "October", Title: "Sea view"}, "ld_a", "October was paid for Sea view"},
		{contract.RepairOpened, contract.Repair{LandlordID: "ld_a", Title: "Tap"}, "ld_a", "Repair asked: Tap"},
		{contract.RepairFixed, contract.Repair{TenantID: "tn_b", Title: "Tap"}, "tn_b", "Repair done: Tap"},
		{contract.ViewingAsked, contract.Viewing{LandlordID: "ld_a", Day: "Monday", Slot: "10"}, "ld_a", "Viewing asked for Monday at 10"},
		{contract.ViewingDecided, contract.Viewing{TenantID: "tn_b", Day: "Monday", Slot: "10", Status: "set"}, "tn_b", "Your viewing on Monday at 10 is confirmed"},
		{contract.ListingRepriced, contract.Repriced{LandlordID: "ld_a", Title: "Sea view", Was: 900, Now: 850}, "ld_a", "Rent for Sea view changed from 900 to 850 EUR"},
	}
	for _, c := range cases {
		notes, err := compose(c.name, raw(t, c.data))
		if err != nil || len(notes) != 1 || notes[0].Person != c.person || notes[0].Text != c.text {
			t.Fatalf("%s: %+v %v", c.name, notes, err)
		}
	}
	both, _ := compose(contract.LeaseEnded, raw(t, contract.Lease{TenantID: "tn_b", LandlordID: "ld_a", Title: "Sea view"}))
	if len(both) != 2 || both[0].Person != "tn_b" || both[1].Person != "ld_a" {
		t.Fatal("both sides hear about the end", both)
	}
	if notes, err := compose("something.else", nil); err != nil || notes != nil {
		t.Fatal(notes, err)
	}
	if _, err := compose(contract.BillPaid, json.RawMessage(`{`)); err == nil {
		t.Fatal("bad payload must fail")
	}
}

func TestInboxIsIdempotentAndReadable(t *testing.T) {
	db := testkit.DB(t, events.Migrations(), Migrations())
	svc := NewService(db)
	consumer := &events.Consumer{DB: db, Name: "notify", Log: zerolog.Nop(), Handlers: svc.Handlers()}
	ev := events.Event{ID: "ev_1", Seq: 1, Name: contract.BillIssued, At: time.Now(), Data: raw(t, contract.Bill{TenantID: "tn_b", Month: "October", Amount: 900, Title: "Sea view"})}
	body, _ := json.Marshal(ev)
	for i := 0; i < 3; i++ {
		if err := consumer.Process(context.Background(), body); err != nil {
			t.Fatal(err)
		}
	}
	other := events.Event{ID: "ev_2", Seq: 2, Name: contract.RepairFixed, Data: raw(t, contract.Repair{TenantID: "tn_b", Title: "Tap"})}
	body, _ = json.Marshal(other)
	if err := consumer.Process(context.Background(), body); err != nil {
		t.Fatal(err)
	}

	router := web.NewRouter(web.Options{Service: "notify", Log: logx.Nop(), Reg: web.NewRegistry()})
	NewAPI(svc).Routes(router)
	call := func(method, path, payload string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(payload)))
		return rec
	}
	rec := call("GET", "/api/notifications?person=tn_b", "")
	var box Inbox
	if err := json.Unmarshal(rec.Body.Bytes(), &box); err != nil || rec.Code != 200 {
		t.Fatal(rec.Code, rec.Body)
	}
	if box.Unread != 2 || len(box.Notifications) != 2 || box.Notifications[0].Kind != "repair" || box.Notifications[1].Text != "New bill for October: 900 EUR for Sea view" {
		t.Fatal("newest first, once per event", box)
	}
	if rec = call("POST", "/api/notifications/read", `{"person":"tn_b"}`); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"read":2`) {
		t.Fatal(rec.Code, rec.Body)
	}
	if rec = call("GET", "/api/notifications?person=tn_b", ""); !strings.Contains(rec.Body.String(), `"unread":0`) {
		t.Fatal(rec.Body)
	}
	if rec = call("GET", "/api/notifications", ""); rec.Code != http.StatusBadRequest {
		t.Fatal(rec.Code)
	}
	if rec = call("GET", "/api/notifications?person=nobody", ""); !strings.Contains(rec.Body.String(), `"notifications":[]`) {
		t.Fatal(rec.Body)
	}
}
