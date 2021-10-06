package upkeep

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

type Counts struct {
	Repairs  int `json:"repairs"`
	Viewings int `json:"viewings"`
}
