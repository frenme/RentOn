package directory

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"rent/domain"
	"rent/kit/fail"
	"rent/kit/store"
)

type repo struct {
	q store.Querier
}

func (r repo) addPerson(ctx context.Context, table, id, name string) error {
	_, err := r.q.ExecContext(ctx, `INSERT INTO `+table+` (id, name) VALUES ($1, $2)`, id, name)
	return err
}

func (r repo) person(ctx context.Context, table, id string) (Person, error) {
	var p Person
	err := r.q.QueryRowContext(ctx, `SELECT id, name FROM `+table+` WHERE id = $1`, id).Scan(&p.ID, &p.Name)
	if store.NoRows(err) {
		return Person{}, fail.Missing("missing " + strings.TrimSuffix(table, "s"))
	}
	return p, err
}

func (r repo) anyPerson(ctx context.Context, id string) (Person, error) {
	var p Person
	err := r.q.QueryRowContext(ctx, `
		SELECT id, name, 'landlord' FROM landlords WHERE id = $1
		UNION ALL
		SELECT id, name, 'tenant' FROM tenants WHERE id = $1`, id).Scan(&p.ID, &p.Name, &p.Role)
	if store.NoRows(err) {
		return Person{}, fail.Missing("missing person")
	}
	return p, err
}

const listingSelect = `
	SELECT l.id, l.landlord_id, ld.name, l.title, l.city, l.street, l.kind, l.rooms, l.floor, l.rent,
	       l.furnished, l.about, COALESCE(s.taken, false)
	FROM listings l
	JOIN landlords ld ON ld.id = l.landlord_id
	LEFT JOIN listing_state s ON s.listing_id = l.id`

type scanner interface {
	Scan(dest ...interface{}) error
}

func scanListing(row scanner) (Listing, error) {
	var l Listing
	err := row.Scan(&l.ID, &l.LandlordID, &l.LandlordName, &l.Title, &l.City, &l.Street, &l.Kind,
		&l.Rooms, &l.Floor, &l.Rent, &l.Furnished, &l.About, &l.Taken)
	return l, err
}

func (r repo) insertListing(ctx context.Context, id string, d Draft) error {
	if _, err := r.q.ExecContext(ctx, `
		INSERT INTO listings (id, landlord_id, title, city, street, kind, rooms, floor, rent, furnished, about)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
		id, d.LandlordID, d.Title, d.City, d.Street, d.Kind, d.Rooms, d.Floor, d.Rent, d.Furnished, d.About); err != nil {
		return err
	}
	_, err := r.q.ExecContext(ctx, `INSERT INTO listing_state (listing_id) VALUES ($1)`, id)
	return err
}

func (r repo) listing(ctx context.Context, id string) (Listing, error) {
	l, err := scanListing(r.q.QueryRowContext(ctx, listingSelect+` WHERE l.id = $1`, id))
	if store.NoRows(err) {
		return Listing{}, fail.Missing("missing listing")
	}
	return l, err
}

func (r repo) lockListing(ctx context.Context, id string) (Listing, error) {
	if _, err := r.q.ExecContext(ctx, `SELECT 1 FROM listings WHERE id = $1 FOR UPDATE`, id); err != nil {
		return Listing{}, err
	}
	return r.listing(ctx, id)
}

func (r repo) listings(ctx context.Context, where string, order string, args ...interface{}) ([]Listing, error) {
	rows, err := r.q.QueryContext(ctx, listingSelect+where+order, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Listing{}
	for rows.Next() {
		l, err := scanListing(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func (r repo) search(ctx context.Context, q Query) ([]Listing, error) {
	var conds []string
	var args []interface{}
	add := func(cond string, value interface{}) {
		args = append(args, value)
		conds = append(conds, fmt.Sprintf(cond, len(args)))
	}
	if q.City != "" {
		add("l.city = $%d", q.City)
	}
	if q.Kind != "" {
		add("l.kind = $%d", q.Kind)
	}
	if q.Rooms != 0 {
		add("l.rooms = $%d", q.Rooms)
	}
	if q.MaxRent != 0 {
		add("l.rent <= $%d", q.MaxRent)
	}
	switch q.Furnished {
	case 1:
		conds = append(conds, "l.furnished")
	case 2:
		conds = append(conds, "NOT l.furnished")
	}
	where := ""
	if len(conds) > 0 {
		where = " WHERE " + strings.Join(conds, " AND ")
	}
	return r.listings(ctx, where, " ORDER BY l.rent, l.title, l.seq", args...)
}

func (r repo) board(ctx context.Context) (map[string]int, error) {
	rows, err := r.q.QueryContext(ctx, `
		SELECT l.city, count(*)
		FROM listings l
		JOIN listing_state s ON s.listing_id = l.id
		WHERE NOT s.taken
		GROUP BY l.city`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	counts := map[string]int{}
	for rows.Next() {
		var city string
		var n int
		if err = rows.Scan(&city, &n); err != nil {
			return nil, err
		}
		counts[city] = n
	}
	return counts, rows.Err()
}

func (r repo) setTaken(ctx context.Context, listingID string, taken bool, seq int64) error {
	_, err := r.q.ExecContext(ctx, `
		UPDATE listing_state SET taken = $2, seq = $3
		WHERE listing_id = $1 AND seq < $3`, listingID, taken, seq)
	return err
}

func (r repo) setRent(ctx context.Context, id string, rent int) error {
	_, err := r.q.ExecContext(ctx, `UPDATE listings SET rent = $2 WHERE id = $1`, id, rent)
	return err
}

func (r repo) addChange(ctx context.Context, c PriceChange) error {
	_, err := r.q.ExecContext(ctx, `INSERT INTO rent_changes (id, listing_id, landlord_id, was, now) VALUES ($1, $2, $3, $4, $5)`,
		c.ID, c.ListingID, c.LandlordID, c.Was, c.Now)
	return err
}

func (r repo) lastReading(ctx context.Context, listingID, kind string) (int, error) {
	var last sql.NullInt64
	err := r.q.QueryRowContext(ctx, `SELECT max(value) FROM readings WHERE listing_id = $1 AND kind = $2`, listingID, kind).Scan(&last)
	if err != nil || !last.Valid {
		return -1, err
	}
	return int(last.Int64), nil
}

func (r repo) addReading(ctx context.Context, row Reading) error {
	_, err := r.q.ExecContext(ctx, `INSERT INTO readings (id, listing_id, landlord_id, kind, value) VALUES ($1, $2, $3, $4, $5)`,
		row.ID, row.ListingID, row.LandlordID, row.Kind, row.Value)
	return err
}

func (r repo) readings(ctx context.Context, listingID string) ([]Reading, error) {
	rows, err := r.q.QueryContext(ctx, `SELECT id, listing_id, landlord_id, kind, value FROM readings WHERE listing_id = $1 ORDER BY seq`, listingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Reading{}
	for rows.Next() {
		var row Reading
		if err = rows.Scan(&row.ID, &row.ListingID, &row.LandlordID, &row.Kind, &row.Value); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

func cityNote(city string) string {
	return domain.CityNotes[city]
}
