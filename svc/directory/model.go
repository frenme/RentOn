package directory

type Person struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Role string `json:"role,omitempty"`
}

type Listing struct {
	ID           string `json:"id"`
	LandlordID   string `json:"landlordId"`
	LandlordName string `json:"landlordName"`
	Title        string `json:"title"`
	City         string `json:"city"`
	Street       string `json:"street"`
	Kind         string `json:"kind"`
	Rooms        int    `json:"rooms"`
	Floor        int    `json:"floor"`
	Rent         int    `json:"rent"`
	Furnished    bool   `json:"furnished"`
	About        string `json:"about"`
	Taken        bool   `json:"taken"`
}

type Draft struct {
	LandlordID string
	Title      string
	City       string
	Street     string
	Kind       string
	About      string
	Rooms      int
	Floor      int
	Rent       int
	Furnished  bool
}

type Query struct {
	City      string
	Kind      string
	Rooms     int
	MaxRent   int
	Furnished int
}

type CityRow struct {
	City     string `json:"city"`
	Note     string `json:"note"`
	Listings int    `json:"listings"`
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
