package events

import (
	"context"
	"encoding/json"
	"time"

	"rent/kit/ids"
	"rent/kit/store"
)

type Event struct {
	ID   string          `json:"id"`
	Seq  int64           `json:"seq"`
	Name string          `json:"name"`
	At   time.Time       `json:"at"`
	Data json.RawMessage `json:"data"`
}

func (e Event) Decode(dst interface{}) error {
	return json.Unmarshal(e.Data, dst)
}

func Emit(ctx context.Context, q store.Querier, name string, payload interface{}) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = q.ExecContext(ctx, `INSERT INTO outbox (event_id, name, data) VALUES ($1, $2, $3)`, ids.New("ev"), name, data)
	return err
}
