package domain

import (
	"strings"

	"rent/kit/fail"
)

var Cities = []string{"Nicosia", "Limassol", "Larnaca", "Paphos"}

var Kinds = []string{"Flat", "Studio", "House"}

var Months = []string{"September", "October", "November", "December", "January"}

var Days = []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}

var Slots = []string{"10", "12", "14", "16", "18"}

var CityNotes = map[string]string{
	"Nicosia":  "Inland capital, warmer in the afternoon",
	"Limassol": "Seafront, castle, and the long promenade",
	"Larnaca":  "Airport, salt lake, and a smaller centre",
	"Paphos":   "Harbour on the west coast",
}

func Known(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

func Name(raw string) (string, error) {
	return required(raw, 24, "bad name")
}

func Title(raw string) (string, error) {
	return required(raw, 40, "bad title")
}

func Street(raw string) (string, error) {
	return required(raw, 40, "bad street")
}

func About(raw string) (string, error) {
	return optional(raw, 160, "bad about")
}

func Note(raw string) (string, error) {
	return optional(raw, 80, "bad note")
}

func required(raw string, limit int, msg string) (string, error) {
	text := strings.TrimSpace(raw)
	if text == "" || len(text) > limit || !plain(text) {
		return "", fail.Invalid(msg)
	}
	return text, nil
}

func optional(raw string, limit int, msg string) (string, error) {
	text := strings.TrimSpace(raw)
	if len(text) > limit || !plain(text) {
		return "", fail.Invalid(msg)
	}
	return text, nil
}

func plain(text string) bool {
	for _, r := range text {
		switch {
		case r == ' ' || r == ',' || r == '.' || r == '-':
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		default:
			return false
		}
	}
	return true
}
