package flats

import (
	"errors"
	"strings"
)

var Cities = []string{"Nicosia", "Limassol", "Larnaca", "Paphos"}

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
	Rooms        int    `json:"rooms"`
	Rent         int    `json:"rent"`
}

type Request struct {
	ID         string `json:"id"`
	ListingID  string `json:"listingId"`
	Title      string `json:"title"`
	City       string `json:"city"`
	Street     string `json:"street"`
	Rooms      int    `json:"rooms"`
	Rent       int    `json:"rent"`
	TenantID   string `json:"tenantId"`
	TenantName string `json:"tenantName"`
	LandlordID string `json:"landlordId"`
	Note       string `json:"note"`
	Status     string `json:"status"`
}

func knownCity(city string) bool {
	for _, item := range Cities {
		if item == city {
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
