package flats

type CityRow struct {
	City     string `json:"city"`
	Note     string `json:"note"`
	Listings int    `json:"listings"`
}

func (s *Store) Board() []CityRow {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows := make([]CityRow, 0, len(Cities))
	for _, city := range Cities {
		row := CityRow{City: city, Note: CityNotes[city]}
		for _, item := range s.Listings {
			if item.City == city && !s.taken(item.ID) {
				row.Listings++
			}
		}
		rows = append(rows, row)
	}
	return rows
}
