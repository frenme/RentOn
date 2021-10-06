package notify

import (
	"context"
	"database/sql"
	"time"

	"rent/contract"
	"rent/kit/events"
	"rent/kit/fail"
)

type Notification struct {
	ID        int64     `json:"id"`
	Kind      string    `json:"kind"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"createdAt"`
	Read      bool      `json:"read"`
}

type Inbox struct {
	Notifications []Notification `json:"notifications"`
	Unread        int            `json:"unread"`
}

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

var names = []string{
	contract.ListingRepriced, contract.RequestCreated, contract.RequestDecided, contract.LeaseOpened,
	contract.LeaseNoticed, contract.LeaseEnded, contract.KeysHanded, contract.BillIssued, contract.BillPaid,
	contract.RepairOpened, contract.RepairFixed, contract.ViewingAsked, contract.ViewingDecided,
}

func (s *Service) Handlers() map[string]events.Handler {
	handlers := make(map[string]events.Handler, len(names))
	for _, name := range names {
		handlers[name] = s.record
	}
	return handlers
}

func (s *Service) record(ctx context.Context, tx *sql.Tx, ev events.Event) error {
	notes, err := compose(ev.Name, ev.Data)
	if err != nil {
		return err
	}
	for _, n := range notes {
		if n.Person == "" {
			continue
		}
		_, err = tx.ExecContext(ctx, `
			INSERT INTO notifications (person_id, kind, text, event_id) VALUES ($1, $2, $3, $4)
			ON CONFLICT (event_id, person_id) DO NOTHING`, n.Person, n.Kind, n.Text, ev.ID)
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) Inbox(ctx context.Context, personID string) (Inbox, error) {
	if personID == "" {
		return Inbox{}, fail.Invalid("missing person")
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, kind, text, created_at, read_at IS NOT NULL
		FROM notifications WHERE person_id = $1 ORDER BY id DESC LIMIT 50`, personID)
	if err != nil {
		return Inbox{}, err
	}
	defer rows.Close()
	out := Inbox{Notifications: []Notification{}}
	for rows.Next() {
		var n Notification
		if err = rows.Scan(&n.ID, &n.Kind, &n.Text, &n.CreatedAt, &n.Read); err != nil {
			return Inbox{}, err
		}
		out.Notifications = append(out.Notifications, n)
	}
	if err = rows.Err(); err != nil {
		return Inbox{}, err
	}
	err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM notifications WHERE person_id = $1 AND read_at IS NULL`, personID).Scan(&out.Unread)
	return out, err
}

func (s *Service) ReadAll(ctx context.Context, personID string) (int64, error) {
	if personID == "" {
		return 0, fail.Invalid("missing person")
	}
	res, err := s.db.ExecContext(ctx, `UPDATE notifications SET read_at = now() WHERE person_id = $1 AND read_at IS NULL`, personID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
