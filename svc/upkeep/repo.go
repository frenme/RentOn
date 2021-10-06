package upkeep

import (
	"context"

	"rent/kit/fail"
	"rent/kit/store"
)

type repo struct {
	q store.Querier
}

func (r repo) tenancyActive(ctx context.Context, listingID, tenantID string) (bool, error) {
	var active bool
	err := r.q.QueryRowContext(ctx, `SELECT active FROM tenancies WHERE listing_id = $1 AND tenant_id = $2`, listingID, tenantID).Scan(&active)
	if store.NoRows(err) {
		return false, nil
	}
	return active, err
}

func (r repo) setTenancy(ctx context.Context, listingID, tenantID string, active bool, seq int64) error {
	_, err := r.q.ExecContext(ctx, `
		INSERT INTO tenancies (listing_id, tenant_id, active, seq) VALUES ($1, $2, $3, $4)
		ON CONFLICT (listing_id, tenant_id) DO UPDATE SET active = EXCLUDED.active, seq = EXCLUDED.seq
		WHERE tenancies.seq < EXCLUDED.seq`, listingID, tenantID, active, seq)
	return err
}

const repairCols = `id, listing_id, tenant_id, landlord_id, title, detail, status`

func scanRepair(row interface{ Scan(...interface{}) error }) (Repair, error) {
	var x Repair
	err := row.Scan(&x.ID, &x.ListingID, &x.TenantID, &x.LandlordID, &x.Title, &x.Detail, &x.Status)
	return x, err
}

func (r repo) insertRepair(ctx context.Context, x Repair) error {
	_, err := r.q.ExecContext(ctx, `INSERT INTO repairs (`+repairCols+`) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		x.ID, x.ListingID, x.TenantID, x.LandlordID, x.Title, x.Detail, x.Status)
	return err
}

func (r repo) lockRepair(ctx context.Context, id string) (Repair, error) {
	x, err := scanRepair(r.q.QueryRowContext(ctx, `SELECT `+repairCols+` FROM repairs WHERE id = $1 FOR UPDATE`, id))
	if store.NoRows(err) {
		return Repair{}, fail.Missing("missing repair")
	}
	return x, err
}

func (r repo) fixRepair(ctx context.Context, id string) error {
	_, err := r.q.ExecContext(ctx, `UPDATE repairs SET status = 'fixed', fixed_at = now() WHERE id = $1`, id)
	return err
}

func (r repo) repairsOf(ctx context.Context, landlordID string) ([]Repair, error) {
	rows, err := r.q.QueryContext(ctx, `SELECT `+repairCols+` FROM repairs WHERE landlord_id = $1 ORDER BY seq DESC`, landlordID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Repair{}
	for rows.Next() {
		x, err := scanRepair(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

const viewingCols = `id, listing_id, tenant_id, landlord_id, day, slot, status`

func scanViewing(row interface{ Scan(...interface{}) error }) (Viewing, error) {
	var x Viewing
	err := row.Scan(&x.ID, &x.ListingID, &x.TenantID, &x.LandlordID, &x.Day, &x.Slot, &x.Status)
	return x, err
}

func (r repo) insertViewing(ctx context.Context, x Viewing) error {
	_, err := r.q.ExecContext(ctx, `INSERT INTO viewings (`+viewingCols+`) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		x.ID, x.ListingID, x.TenantID, x.LandlordID, x.Day, x.Slot, x.Status)
	return err
}

func (r repo) lockViewing(ctx context.Context, id string) (Viewing, error) {
	x, err := scanViewing(r.q.QueryRowContext(ctx, `SELECT `+viewingCols+` FROM viewings WHERE id = $1 FOR UPDATE`, id))
	if store.NoRows(err) {
		return Viewing{}, fail.Missing("missing viewing")
	}
	return x, err
}

func (r repo) setViewing(ctx context.Context, id, status string) error {
	_, err := r.q.ExecContext(ctx, `UPDATE viewings SET status = $2 WHERE id = $1`, id, status)
	return err
}

func (r repo) viewingsOf(ctx context.Context, landlordID string) ([]Viewing, error) {
	rows, err := r.q.QueryContext(ctx, `SELECT `+viewingCols+` FROM viewings WHERE landlord_id = $1 ORDER BY seq DESC`, landlordID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Viewing{}
	for rows.Next() {
		x, err := scanViewing(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

func (r repo) counts(ctx context.Context, landlordID string) (Counts, error) {
	var c Counts
	err := r.q.QueryRowContext(ctx, `
		SELECT
		  (SELECT count(*) FROM repairs WHERE landlord_id = $1 AND status = 'open'),
		  (SELECT count(*) FROM viewings WHERE landlord_id = $1 AND status = 'asked')`, landlordID).Scan(&c.Repairs, &c.Viewings)
	return c, err
}
