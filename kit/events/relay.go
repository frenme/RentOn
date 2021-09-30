package events

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/lib/pq"
	"github.com/rs/zerolog"

	"rent/kit/store"
)

type Publisher interface {
	Publish(ctx context.Context, name, msgID string, data []byte) error
}

type Relay struct {
	DB    *sql.DB
	Pub   Publisher
	Log   zerolog.Logger
	Every time.Duration
	Batch int
}

func (r *Relay) Run(ctx context.Context) error {
	every := r.Every
	if every <= 0 {
		every = 250 * time.Millisecond
	}
	tick := time.NewTicker(every)
	defer tick.Stop()
	sweep := time.NewTicker(10 * time.Minute)
	defer sweep.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-tick.C:
			if _, err := r.Flush(ctx); err != nil && ctx.Err() == nil {
				r.Log.Warn().Err(err).Msg("outbox flush")
			}
		case <-sweep.C:
			_, err := r.DB.ExecContext(ctx, `DELETE FROM outbox WHERE sent_at < now() - interval '7 days'`)
			if err != nil && ctx.Err() == nil {
				r.Log.Warn().Err(err).Msg("outbox cleanup")
			}
		}
	}
}

func (r *Relay) Flush(ctx context.Context) (int, error) {
	batch := r.Batch
	if batch <= 0 {
		batch = 50
	}
	total := 0
	for {
		n, err := r.flushOnce(ctx, batch)
		total += n
		if err != nil || n < batch {
			return total, err
		}
	}
}

type pending struct {
	id    int64
	event Event
}

func (r *Relay) flushOnce(ctx context.Context, batch int) (int, error) {
	sent := 0
	err := store.InTx(ctx, r.DB, func(tx *sql.Tx) error {
		sent = 0
		rows, err := tx.QueryContext(ctx, `SELECT id, event_id, name, data, created_at FROM outbox WHERE sent_at IS NULL ORDER BY id LIMIT $1 FOR UPDATE SKIP LOCKED`, batch)
		if err != nil {
			return err
		}
		var list []pending
		for rows.Next() {
			var p pending
			var data []byte
			if err = rows.Scan(&p.id, &p.event.ID, &p.event.Name, &data, &p.event.At); err != nil {
				rows.Close()
				return err
			}
			p.event.Seq = p.id
			p.event.Data = json.RawMessage(data)
			list = append(list, p)
		}
		if err = rows.Err(); err != nil {
			return err
		}
		rows.Close()
		done := make([]int64, 0, len(list))
		var publishErr error
		for _, p := range list {
			body, err := json.Marshal(p.event)
			if err != nil {
				return err
			}
			if publishErr = r.Pub.Publish(ctx, p.event.Name, p.event.ID, body); publishErr != nil {
				break
			}
			done = append(done, p.id)
		}
		if len(done) > 0 {
			if _, err = tx.ExecContext(ctx, `UPDATE outbox SET sent_at = now() WHERE id = ANY($1)`, pq.Array(done)); err != nil {
				return err
			}
		}
		sent = len(done)
		if publishErr != nil {
			r.Log.Warn().Err(publishErr).Int("sent", sent).Msg("publish stopped")
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return sent, nil
}
