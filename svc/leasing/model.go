package leasing

type Request struct {
	ID         string `json:"id"`
	ListingID  string `json:"listingId"`
	Title      string `json:"title"`
	City       string `json:"city"`
	Street     string `json:"street"`
	Kind       string `json:"kind"`
	Rooms      int    `json:"rooms"`
	Floor      int    `json:"floor"`
	Rent       int    `json:"rent"`
	Furnished  bool   `json:"furnished"`
	TenantID   string `json:"tenantId"`
	TenantName string `json:"tenantName"`
	LandlordID string `json:"landlordId"`
	Note       string `json:"note"`
	MoveIn     string `json:"moveIn"`
	Status     string `json:"status"`
}

type Lease struct {
	ID         string `json:"id"`
	RequestID  string `json:"requestId"`
	ListingID  string `json:"listingId"`
	TenantID   string `json:"tenantId"`
	LandlordID string `json:"landlordId"`
	Months     int    `json:"months"`
	Rent       int    `json:"rent"`
	Deposit    int    `json:"deposit"`
	MoveIn     string `json:"moveIn"`
	Status     string `json:"status"`
	Keys       bool   `json:"keys"`
	Title      string `json:"-"`
}

type Bill struct {
	ID      string `json:"id"`
	LeaseID string `json:"leaseId"`
	Month   string `json:"month"`
	Amount  int    `json:"amount"`
	Paid    bool   `json:"paid"`
}

type Inspection struct {
	ID         string `json:"id"`
	LeaseID    string `json:"leaseId"`
	LandlordID string `json:"landlordId"`
	Note       string `json:"note"`
	Ok         bool   `json:"ok"`
}

type Statement struct {
	Collected int `json:"collected"`
	Deposit   int `json:"deposit"`
	Unpaid    int `json:"unpaid"`
	Leases    int `json:"leases"`
}
