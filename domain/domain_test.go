package domain

import "testing"

func TestTextRules(t *testing.T) {
	if _, err := Name("  "); err == nil || err.Error() != "bad name" {
		t.Fatal(err)
	}
	if got, err := Name(" Ada "); err != nil || got != "Ada" {
		t.Fatal(got, err)
	}
	if _, err := Name("Ada<script>"); err == nil {
		t.Fatal("markup must be rejected")
	}
	if _, err := Street(""); err == nil || err.Error() != "bad street" {
		t.Fatal(err)
	}
	if got, err := Note(""); err != nil || got != "" {
		t.Fatal("empty note is fine", got, err)
	}
	long := make([]byte, 81)
	for i := range long {
		long[i] = 'a'
	}
	if _, err := Note(string(long)); err == nil {
		t.Fatal("long note")
	}
	if !Known(Cities, "Paphos") || Known(Cities, "Athens") || !Known(Months, "January") {
		t.Fatal("reference data")
	}
}
