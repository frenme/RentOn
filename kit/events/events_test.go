package events_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/rs/zerolog"

	"rent/kit/events"
	"rent/kit/store"
	"rent/kit/testkit"
)

type thing struct {
	N int `json:"n"`
}

func emit(t *testing.T, db *sql.DB, n int) {
	t.Helper()
	err := store.InTx(context.Background(), db, func(tx *sql.Tx) error {
		return events.Emit(context.Background(), tx, "thing.happened", thing{N: n})
	})
	if err != nil {
		t.Fatal(err)
	}
}

func pendingCount(t *testing.T, db *sql.DB) int {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM outbox WHERE sent_at IS NULL`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

type flaky struct {
	mu     sync.Mutex
	names  []string
	failAt int
}

func (f *flaky) Publish(ctx context.Context, name, msgID string, data []byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.names) == f.failAt {
		return errors.New("bus is down")
	}
	f.names = append(f.names, msgID)
	return nil
}

func TestRollbackPublishesNothing(t *testing.T) {
	db := testkit.DB(t, events.Migrations())
	err := store.InTx(context.Background(), db, func(tx *sql.Tx) error {
		if err := events.Emit(context.Background(), tx, "thing.happened", thing{N: 1}); err != nil {
			return err
		}
		return errors.New("business rule failed")
	})
	if err == nil || pendingCount(t, db) != 0 {
		t.Fatal("rolled back event must not stay in outbox", err)
	}
}

func TestRelayKeepsOrderAndRetriesTheRest(t *testing.T) {
	db := testkit.DB(t, events.Migrations())
	for i := 1; i <= 3; i++ {
		emit(t, db, i)
	}
	pub := &flaky{failAt: 2}
	relay := &events.Relay{DB: db, Pub: pub, Log: zerolog.Nop(), Batch: 10}
	sent, err := relay.Flush(context.Background())
	if err != nil || sent != 2 {
		t.Fatal(sent, err)
	}
	if pendingCount(t, db) != 1 {
		t.Fatal("one event should wait for the next round")
	}
	pub.mu.Lock()
	pub.failAt = -1
	pub.mu.Unlock()
	sent, err = relay.Flush(context.Background())
	if err != nil || sent != 1 || pendingCount(t, db) != 0 {
		t.Fatal(sent, err)
	}
}

func TestConsumerIsIdempotent(t *testing.T) {
	db := testkit.DB(t, events.Migrations())
	if _, err := db.Exec(`CREATE TABLE seen (event_id text)`); err != nil {
		t.Fatal(err)
	}
	consumer := &events.Consumer{DB: db, Name: "test", Log: zerolog.Nop(), Handlers: map[string]events.Handler{
		"thing.happened": func(ctx context.Context, tx *sql.Tx, ev events.Event) error {
			_, err := tx.ExecContext(ctx, `INSERT INTO seen VALUES ($1)`, ev.ID)
			return err
		},
	}}
	body, _ := json.Marshal(events.Event{ID: "ev_1", Seq: 1, Name: "thing.happened", At: time.Now(), Data: json.RawMessage(`{"n":1}`)})
	for i := 0; i < 3; i++ {
		if err := consumer.Process(context.Background(), body); err != nil {
			t.Fatal(err)
		}
	}
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM seen`).Scan(&n); err != nil || n != 1 {
		t.Fatal(n, err)
	}
}

func TestFailedHandlerLeavesNoTrace(t *testing.T) {
	db := testkit.DB(t, events.Migrations())
	if _, err := db.Exec(`CREATE TABLE seen (event_id text)`); err != nil {
		t.Fatal(err)
	}
	broken := true
	consumer := &events.Consumer{DB: db, Name: "test", Log: zerolog.Nop(), Handlers: map[string]events.Handler{
		"thing.happened": func(ctx context.Context, tx *sql.Tx, ev events.Event) error {
			if _, err := tx.ExecContext(ctx, `INSERT INTO seen VALUES ($1)`, ev.ID); err != nil {
				return err
			}
			if broken {
				return errors.New("not yet")
			}
			return nil
		},
	}}
	body, _ := json.Marshal(events.Event{ID: "ev_2", Seq: 2, Name: "thing.happened", Data: json.RawMessage(`{}`)})
	if err := consumer.Process(context.Background(), body); err == nil {
		t.Fatal("handler error must surface")
	}
	var seen, inbox int
	db.QueryRow(`SELECT count(*) FROM seen`).Scan(&seen)
	db.QueryRow(`SELECT count(*) FROM inbox`).Scan(&inbox)
	if seen != 0 || inbox != 0 {
		t.Fatal("failed attempt must roll back", seen, inbox)
	}
	broken = false
	if err := consumer.Process(context.Background(), body); err != nil {
		t.Fatal(err)
	}
	db.QueryRow(`SELECT count(*) FROM seen`).Scan(&seen)
	if seen != 1 {
		t.Fatal("retry must apply once", seen)
	}
}

func TestPoisonAndUnknownEvents(t *testing.T) {
	db := testkit.DB(t, events.Migrations())
	consumer := &events.Consumer{DB: db, Name: "test", Log: zerolog.Nop(), Handlers: map[string]events.Handler{}}
	if err := consumer.Process(context.Background(), []byte("garbage")); err == nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(events.Event{ID: "ev_3", Name: "other.thing", Data: json.RawMessage(`{}`)})
	if err := consumer.Process(context.Background(), body); err != nil {
		t.Fatal(err)
	}
}

func TestThroughNATS(t *testing.T) {
	db := testkit.DB(t, events.Migrations())
	bus := testkit.Bus(t)
	got := make(chan events.Event, 4)
	consumer := &events.Consumer{DB: db, Bus: bus, Name: "test", Log: zerolog.Nop(), Handlers: map[string]events.Handler{
		"thing.happened": func(ctx context.Context, tx *sql.Tx, ev events.Event) error {
			got <- ev
			return nil
		},
	}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- consumer.Run(ctx) }()
	time.Sleep(300 * time.Millisecond)
	emit(t, db, 7)
	relay := &events.Relay{DB: db, Pub: bus, Log: zerolog.Nop()}
	if sent, err := relay.Flush(ctx); err != nil || sent != 1 {
		t.Fatal(sent, err)
	}
	select {
	case ev := <-got:
		var payload thing
		if err := ev.Decode(&payload); err != nil || payload.N != 7 || ev.Seq == 0 || ev.Name != "thing.happened" {
			t.Fatal(ev, err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("event did not arrive")
	}
	if sent, _ := relay.Flush(ctx); sent != 0 {
		t.Fatal("nothing is left to send")
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
