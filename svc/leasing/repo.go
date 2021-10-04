package leasing

import (
	"context"

	"rent/kit/fail"
	"rent/kit/store"
)

type repo struct {
	q store.Querier
}

type scanner interface {
	Scan(dest ...interface{}) error
}

const requestCols = `id, listing_id, title, city, street, kind, rooms, floor, rent, furnished, tenant_id, tenant_name, landlord_id, note, move_in, status`

func scanRequest(row scanner) (Request, error) {
	var r Request
	err := row.Scan(&r.ID, &r.ListingID, &r.Title, &r.City, &r.Street, &r.Kind, &r.Rooms, &r.Floor, &r.Rent,
		&r.Furnished, &r.TenantID, &r.TenantName, &r.LandlordID, &r.Note, &r.MoveIn, &r.Status)
	return r, err
}

func (r repo) lockListing(ctx context.Context, listingID string) error {
	_, err := r.q.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, listingID)
	return err
}

func (r repo) holdExists(ctx context.Context, listingID string) (bool, error) {
	var held bool
	err := r.q.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM holds WHERE listing_id = $1)`, listingID).Scan(&held)
	return held, err
}

func (r repo) insertRequest(ctx context.Context, q Request) error {
	_, err := r.q.ExecContext(ctx, `
		INSERT INTO requests (`+requestCols+`)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)`,
		q.ID, q.ListingID, q.Title, q.City, q.Street, q.Kind, q.Rooms, q.Floor, q.Rent, q.Furnished,
		q.TenantID, q.TenantName, q.LandlordID, q.Note, q.MoveIn, q.Status)
	return err
}

func (r repo) request(ctx context.Context, id string, lock bool) (Request, error) {
	query := `SELECT ` + requestCols + ` FROM requests WHERE id = $1`
	if lock {
		query += ` FOR UPDATE`
	}
	q, err := scanRequest(r.q.QueryRowContext(ctx, query, id))
	if store.NoRows(err) {
		return Request{}, fail.Missing("missing request")
	}
	return q, err
}

func (r repo) setRequestStatus(ctx context.Context, id, status string) error {
	_, err := r.q.ExecContext(ctx, `UPDATE requests SET status = $2, decided_at = now() WHERE id = $1`, id, status)
	return err
}

func (r repo) declineOthers(ctx context.Context, listingID, keepID string) ([]Request, error) {
	rows, err := r.q.QueryContext(ctx, `
		UPDATE requests SET status = 'declined', decided_at = now()
		WHERE listing_id = $1 AND status = 'pending' AND id <> $2
		RETURNING `+requestCols, listingID, keepID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Request
	for rows.Next() {
		q, err := scanRequest(rows)
		if err != nil {
			return nil, err
		}
		q.Status = "declined"
		out = append(out, q)
	}
	return out, rows.Err()
}

func (r repo) requests(ctx context.Context, column, id string) ([]Request, error) {
	rows, err := r.q.QueryContext(ctx, `SELECT `+requestCols+` FROM requests WHERE `+column+` = $1 ORDER BY seq`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Request{}
	for rows.Next() {
		q, err := scanRequest(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, q)
	}
	return out, rows.Err()
}

func (r repo) insertHold(ctx context.Context, q Request) error {
	_, err := r.q.ExecContext(ctx, `INSERT INTO holds (listing_id, request_id, tenant_id, landlord_id) VALUES ($1, $2, $3, $4)`,
		q.ListingID, q.ID, q.TenantID, q.LandlordID)
	return err
}

func (r repo) deleteHold(ctx context.Context, listingID, requestID string) error {
	_, err := r.q.ExecContext(ctx, `DELETE FROM holds WHERE listing_id = $1 AND request_id = $2`, listingID, requestID)
	return err
}

const leaseCols = `id, request_id, listing_id, tenant_id, landlord_id, months, rent, deposit, move_in, status, keys, title`

func scanLease(row scanner) (Lease, error) {
	var l Lease
	err := row.Scan(&l.ID, &l.RequestID, &l.ListingID, &l.TenantID, &l.LandlordID, &l.Months, &l.Rent, &l.Deposit,
		&l.MoveIn, &l.Status, &l.Keys, &l.Title)
	return l, err
}

func (r repo) insertLease(ctx context.Context, l Lease) error {
	_, err := r.q.ExecContext(ctx, `
		INSERT INTO leases (`+leaseCols+`) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
		l.ID, l.RequestID, l.ListingID, l.TenantID, l.LandlordID, l.Months, l.Rent, l.Deposit, l.MoveIn, l.Status, l.Keys, l.Title)
	return err
}

func (r repo) lease(ctx context.Context, id string, lock bool) (Lease, error) {
	query := `SELECT ` + leaseCols + ` FROM leases WHERE id = $1`
	if lock {
		query += ` FOR UPDATE`
	}
	l, err := scanLease(r.q.QueryRowContext(ctx, query, id))
	if store.NoRows(err) {
		return Lease{}, fail.Missing("missing lease")
	}
	return l, err
}

func (r repo) setLeaseStatus(ctx context.Context, id, status string) error {
	_, err := r.q.ExecContext(ctx, `UPDATE leases SET status = $2, ended_at = CASE WHEN $2 = 'ended' THEN now() ELSE NULL END WHERE id = $1`, id, status)
	return err
}

func (r repo) setKeys(ctx context.Context, id string) error {
	_, err := r.q.ExecContext(ctx, `UPDATE leases SET keys = true WHERE id = $1`, id)
	return err
}

func (r repo) leasesOf(ctx context.Context, personID string) ([]Lease, error) {
	rows, err := r.q.QueryContext(ctx, `SELECT `+leaseCols+` FROM leases WHERE landlord_id = $1 OR tenant_id = $1 ORDER BY seq DESC`, personID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Lease{}
	for rows.Next() {
		l, err := scanLease(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func (r repo) billCount(ctx context.Context, leaseID, month string) (total int, same bool, err error) {
	err = r.q.QueryRowContext(ctx, `SELECT count(*), COALESCE(bool_or(month = $2), false) FROM bills WHERE lease_id = $1`, leaseID, month).Scan(&total, &same)
	return
}

func (r repo) insertBill(ctx context.Context, b Bill) error {
	_, err := r.q.ExecContext(ctx, `INSERT INTO bills (id, lease_id, month, amount) VALUES ($1, $2, $3, $4)`, b.ID, b.LeaseID, b.Month, b.Amount)
	return err
}

func (r repo) billWithLease(ctx context.Context, id string) (Bill, Lease, error) {
	var b Bill
	var l Lease
	err := r.q.QueryRowContext(ctx, `
		SELECT b.id, b.lease_id, b.month, b.amount, b.paid,
		       l.id, l.request_id, l.listing_id, l.tenant_id, l.landlord_id, l.months, l.rent, l.deposit, l.move_in, l.status, l.keys, l.title
		FROM bills b JOIN leases l ON l.id = b.lease_id
		WHERE b.id = $1 FOR UPDATE OF b`, id).Scan(
		&b.ID, &b.LeaseID, &b.Month, &b.Amount, &b.Paid,
		&l.ID, &l.RequestID, &l.ListingID, &l.TenantID, &l.LandlordID, &l.Months, &l.Rent, &l.Deposit, &l.MoveIn, &l.Status, &l.Keys, &l.Title)
	if store.NoRows(err) {
		return Bill{}, Lease{}, fail.Missing("missing bill")
	}
	return b, l, err
}

func (r repo) markPaid(ctx context.Context, id string) error {
	_, err := r.q.ExecContext(ctx, `UPDATE bills SET paid = true, paid_at = now() WHERE id = $1`, id)
	return err
}

func (r repo) unpaidBills(ctx context.Context, leaseID string) (int, error) {
	var n int
	err := r.q.QueryRowContext(ctx, `SELECT count(*) FROM bills WHERE lease_id = $1 AND NOT paid`, leaseID).Scan(&n)
	return n, err
}

func (r repo) bills(ctx context.Context, leaseID string) ([]Bill, error) {
	rows, err := r.q.QueryContext(ctx, `SELECT id, lease_id, month, amount, paid FROM bills WHERE lease_id = $1 ORDER BY seq`, leaseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Bill{}
	for rows.Next() {
		var b Bill
		if err = rows.Scan(&b.ID, &b.LeaseID, &b.Month, &b.Amount, &b.Paid); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func (r repo) openRepairs(ctx context.Context, listingID string) (int, error) {
	var n int
	err := r.q.QueryRowContext(ctx, `SELECT count(*) FROM open_repairs WHERE listing_id = $1 AND open`, listingID).Scan(&n)
	return n, err
}

func (r repo) setRepair(ctx context.Context, id, listingID string, open bool, seq int64) error {
	_, err := r.q.ExecContext(ctx, `
		INSERT INTO open_repairs (repair_id, listing_id, open, seq) VALUES ($1, $2, $3, $4)
		ON CONFLICT (repair_id) DO UPDATE SET open = EXCLUDED.open, seq = EXCLUDED.seq
		WHERE open_repairs.seq < EXCLUDED.seq`, id, listingID, open, seq)
	return err
}

func (r repo) saveInspection(ctx context.Context, row Inspection) (Inspection, error) {
	err := r.q.QueryRowContext(ctx, `
		INSERT INTO inspections (id, lease_id, landlord_id, note, ok) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (lease_id) DO UPDATE SET note = EXCLUDED.note, ok = EXCLUDED.ok, updated_at = now()
		RETURNING id`, row.ID, row.LeaseID, row.LandlordID, row.Note, row.Ok).Scan(&row.ID)
	return row, err
}

func (r repo) inspectionOK(ctx context.Context, leaseID string) (bool, error) {
	var ok bool
	err := r.q.QueryRowContext(ctx, `SELECT ok FROM inspections WHERE lease_id = $1`, leaseID).Scan(&ok)
	if store.NoRows(err) {
		return false, nil
	}
	return ok, err
}

func (r repo) statement(ctx context.Context, landlordID string) (Statement, error) {
	var s Statement
	err := r.q.QueryRowContext(ctx, `
		SELECT
		  (SELECT count(*) FROM leases WHERE landlord_id = $1 AND status IN ('active', 'notice')),
		  (SELECT COALESCE(sum(deposit), 0) FROM leases WHERE landlord_id = $1 AND status IN ('active', 'notice')),
		  (SELECT COALESCE(sum(b.amount), 0) FROM bills b JOIN leases l ON l.id = b.lease_id WHERE l.landlord_id = $1 AND b.paid),
		  (SELECT count(*) FROM bills b JOIN leases l ON l.id = b.lease_id WHERE l.landlord_id = $1 AND NOT b.paid AND l.status IN ('active', 'notice'))`,
		landlordID).Scan(&s.Leases, &s.Deposit, &s.Collected, &s.Unpaid)
	return s, err
}
