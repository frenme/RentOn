package flats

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
}

type Bill struct {
	ID      string `json:"id"`
	LeaseID string `json:"leaseId"`
	Month   string `json:"month"`
	Amount  int    `json:"amount"`
	Paid    bool   `json:"paid"`
}

type Repair struct {
	ID         string `json:"id"`
	ListingID  string `json:"listingId"`
	TenantID   string `json:"tenantId"`
	LandlordID string `json:"landlordId"`
	Title      string `json:"title"`
	Detail     string `json:"detail"`
	Status     string `json:"status"`
}

type Viewing struct {
	ID         string `json:"id"`
	ListingID  string `json:"listingId"`
	TenantID   string `json:"tenantId"`
	LandlordID string `json:"landlordId"`
	Day        string `json:"day"`
	Slot       string `json:"slot"`
	Status     string `json:"status"`
}

type Reading struct {
	ID         string `json:"id"`
	ListingID  string `json:"listingId"`
	LandlordID string `json:"landlordId"`
	Kind       string `json:"kind"`
	Value      int    `json:"value"`
}

type PriceChange struct {
	ID         string `json:"id"`
	ListingID  string `json:"listingId"`
	LandlordID string `json:"landlordId"`
	Was        int    `json:"was"`
	Now        int    `json:"now"`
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
	Repairs   int `json:"repairs"`
	Viewings  int `json:"viewings"`
}
