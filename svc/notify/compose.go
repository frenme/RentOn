package notify

import (
	"encoding/json"
	"fmt"

	"rent/contract"
)

type note struct {
	Person string
	Kind   string
	Text   string
}

func compose(name string, data json.RawMessage) ([]note, error) {
	switch name {
	case contract.RequestCreated, contract.RequestDecided:
		var q contract.Request
		if err := json.Unmarshal(data, &q); err != nil {
			return nil, err
		}
		return requestNotes(name, q), nil
	case contract.LeaseOpened, contract.LeaseNoticed, contract.LeaseEnded, contract.KeysHanded:
		var l contract.Lease
		if err := json.Unmarshal(data, &l); err != nil {
			return nil, err
		}
		return leaseNotes(name, l), nil
	case contract.BillIssued, contract.BillPaid:
		var b contract.Bill
		if err := json.Unmarshal(data, &b); err != nil {
			return nil, err
		}
		return billNotes(name, b), nil
	case contract.RepairOpened, contract.RepairFixed:
		var r contract.Repair
		if err := json.Unmarshal(data, &r); err != nil {
			return nil, err
		}
		return repairNotes(name, r), nil
	case contract.ViewingAsked, contract.ViewingDecided:
		var v contract.Viewing
		if err := json.Unmarshal(data, &v); err != nil {
			return nil, err
		}
		return viewingNotes(name, v), nil
	case contract.ListingRepriced:
		var p contract.Repriced
		if err := json.Unmarshal(data, &p); err != nil {
			return nil, err
		}
		return []note{{p.LandlordID, "price", fmt.Sprintf("Rent for %s changed from %d to %d EUR", p.Title, p.Was, p.Now)}}, nil
	}
	return nil, nil
}

func requestNotes(name string, q contract.Request) []note {
	if name == contract.RequestCreated {
		return []note{{q.LandlordID, "request", fmt.Sprintf("New request from %s for %s", q.TenantName, q.Title)}}
	}
	if q.Status == "withdrawn" {
		return []note{{q.LandlordID, "request", fmt.Sprintf("%s withdrew the request for %s", q.TenantName, q.Title)}}
	}
	return []note{{q.TenantID, "request", fmt.Sprintf("Your request for %s was %s", q.Title, q.Status)}}
}

func leaseNotes(name string, l contract.Lease) []note {
	switch name {
	case contract.LeaseOpened:
		return []note{{l.TenantID, "lease", fmt.Sprintf("The lease for %s is open for %d months", l.Title, l.Months)}}
	case contract.LeaseNoticed:
		return []note{{l.LandlordID, "lease", fmt.Sprintf("The tenant gave notice for %s", l.Title)}}
	case contract.KeysHanded:
		return []note{{l.TenantID, "lease", fmt.Sprintf("The flat check for %s is done and the keys are handed over", l.Title)}}
	}
	text := fmt.Sprintf("The lease for %s has ended", l.Title)
	return []note{{l.TenantID, "lease", text}, {l.LandlordID, "lease", text}}
}

func billNotes(name string, b contract.Bill) []note {
	if name == contract.BillIssued {
		return []note{{b.TenantID, "bill", fmt.Sprintf("New bill for %s: %d EUR for %s", b.Month, b.Amount, b.Title)}}
	}
	return []note{{b.LandlordID, "bill", fmt.Sprintf("%s was paid for %s", b.Month, b.Title)}}
}

func repairNotes(name string, r contract.Repair) []note {
	if name == contract.RepairOpened {
		return []note{{r.LandlordID, "repair", fmt.Sprintf("Repair asked: %s", r.Title)}}
	}
	return []note{{r.TenantID, "repair", fmt.Sprintf("Repair done: %s", r.Title)}}
}

func viewingNotes(name string, v contract.Viewing) []note {
	if name == contract.ViewingAsked {
		return []note{{v.LandlordID, "viewing", fmt.Sprintf("Viewing asked for %s at %s", v.Day, v.Slot)}}
	}
	state := "missed"
	if v.Status == "set" {
		state = "confirmed"
	}
	return []note{{v.TenantID, "viewing", fmt.Sprintf("Your viewing on %s at %s is %s", v.Day, v.Slot, state)}}
}
