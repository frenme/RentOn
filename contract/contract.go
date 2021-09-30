package contract

const (
	ListingRepriced = "listing.repriced"
	RequestCreated  = "request.created"
	RequestDecided  = "request.decided"
	HoldPlaced      = "hold.placed"
	HoldReleased    = "hold.released"
	LeaseOpened     = "lease.opened"
	LeaseNoticed    = "lease.noticed"
	LeaseEnded      = "lease.ended"
	BillIssued      = "bill.issued"
	BillPaid        = "bill.paid"
	KeysHanded      = "keys.handed"
	RepairOpened    = "repair.opened"
	RepairFixed     = "repair.fixed"
	ViewingAsked    = "viewing.asked"
	ViewingDecided  = "viewing.decided"
)

type Hold struct {
	ListingID  string `json:"listingId"`
	RequestID  string `json:"requestId"`
	TenantID   string `json:"tenantId"`
	LandlordID string `json:"landlordId"`
	Title      string `json:"title"`
}

type Request struct {
	RequestID  string `json:"requestId"`
	ListingID  string `json:"listingId"`
	Title      string `json:"title"`
	TenantID   string `json:"tenantId"`
	TenantName string `json:"tenantName"`
	LandlordID string `json:"landlordId"`
	Status     string `json:"status"`
}

type Lease struct {
	LeaseID    string `json:"leaseId"`
	ListingID  string `json:"listingId"`
	Title      string `json:"title"`
	TenantID   string `json:"tenantId"`
	LandlordID string `json:"landlordId"`
	Months     int    `json:"months"`
	Rent       int    `json:"rent"`
}

type Bill struct {
	BillID     string `json:"billId"`
	LeaseID    string `json:"leaseId"`
	Title      string `json:"title"`
	TenantID   string `json:"tenantId"`
	LandlordID string `json:"landlordId"`
	Month      string `json:"month"`
	Amount     int    `json:"amount"`
}

type Repair struct {
	RepairID   string `json:"repairId"`
	ListingID  string `json:"listingId"`
	TenantID   string `json:"tenantId"`
	LandlordID string `json:"landlordId"`
	Title      string `json:"title"`
	Open       bool   `json:"open"`
}

type Viewing struct {
	ViewingID  string `json:"viewingId"`
	ListingID  string `json:"listingId"`
	TenantID   string `json:"tenantId"`
	LandlordID string `json:"landlordId"`
	Day        string `json:"day"`
	Slot       string `json:"slot"`
	Status     string `json:"status"`
}

type Repriced struct {
	ListingID  string `json:"listingId"`
	LandlordID string `json:"landlordId"`
	Title      string `json:"title"`
	Was        int    `json:"was"`
	Now        int    `json:"now"`
}
