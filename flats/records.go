package flats

import (
	"errors"
	"strings"
)

var Cities = []string{"Nicosia", "Limassol", "Larnaca", "Paphos"}

var Kinds = []string{"Flat", "Studio", "House"}

var Months = []string{"September", "October", "November", "December", "January"}

var CityNotes = map[string]string{
	"Nicosia":  "Inland capital, warmer in the afternoon",
	"Limassol": "Seafront, castle, and the long promenade",
	"Larnaca":  "Airport, salt lake, and a smaller centre",
	"Paphos":   "Harbour on the west coast",
}

type Landlord struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Tenant struct {
	ID   string `json:"id"`
	Name string `json:"name"`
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

func knownCity(city string) bool {
	return known(Cities, city)
}

func knownKind(kind string) bool {
	return known(Kinds, kind)
}

func knownMonth(month string) bool {
	return known(Months, month)
}

func known(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

func cleanName(raw string) (string, error) {
	return requiredLine(raw, 24, "bad name")
}

func cleanTitle(raw string) (string, error) {
	return requiredLine(raw, 40, "bad title")
}

func cleanStreet(raw string) (string, error) {
	text := strings.TrimSpace(raw)
	if text == "" {
		return "", errors.New("bad street")
	}
	if len(text) > 40 || !lineText(text) {
		return "", errors.New("bad street")
	}
	return text, nil
}

func cleanAbout(raw string) (string, error) {
	text := strings.TrimSpace(raw)
	if len(text) > 160 || !lineText(text) {
		return "", errors.New("bad about")
	}
	return text, nil
}

func cleanNote(raw string) (string, error) {
	text := strings.TrimSpace(raw)
	if len(text) > 80 || !lineText(text) {
		return "", errors.New("bad note")
	}
	return text, nil
}

func requiredLine(raw string, limit int, msg string) (string, error) {
	text := strings.TrimSpace(raw)
	if text == "" || len(text) > limit || !lineText(text) {
		return "", errors.New(msg)
	}
	return text, nil
}

func lineText(text string) bool {
	for _, r := range text {
		if r == ' ' || r == ',' || r == '.' || r == '-' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			continue
		}
		return false
	}
	return true
}
