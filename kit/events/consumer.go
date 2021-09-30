package events

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/rs/zerolog"
)

type Handler func(ctx context.Context, tx *sql.Tx, ev Event) error

type Consumer struct {
	DB       *sql.DB
	Bus      *Bus
	Name     string
	Log      zerolog.Logger
	Handlers map[string]Handler
	Counter  *prometheus.CounterVec
}

func NewCounter(reg prometheus.Registerer, service string) *prometheus.CounterVec {
	counter := prometheus.NewCounterVec(prometheus.CounterOpts{
		Name:        "events_handled_total",
		Help:        "Consumed events by name and result.",
		ConstLabels: prometheus.Labels{"service": service},
	}, []string{"event", "result"})
	reg.MustRegister(counter)
	return counter
}

var errPoison = errors.New("unreadable event")

func (c *Consumer) Run(ctx context.Context) error {
	subs := make([]*nats.Subscription, 0, len(c.Handlers))
	for name := range c.Handlers {
		sub, err := c.Bus.Listen(c.Name, name, c.receive(ctx))
		if err != nil {
			return err
		}
		subs = append(subs, sub)
	}
	<-ctx.Done()
	for _, sub := range subs {
		_ = sub.Unsubscribe()
	}
	return nil
}

func (c *Consumer) receive(ctx context.Context) nats.MsgHandler {
	return func(msg *nats.Msg) {
		err := c.Process(ctx, msg.Data)
		switch {
		case err == nil:
			_ = msg.Ack()
		case errors.Is(err, errPoison):
			c.Log.Error().Err(err).Str("subject", msg.Subject).Msg("event dropped")
			_ = msg.Term()
		default:
			c.Log.Warn().Err(err).Str("subject", msg.Subject).Msg("event will be retried")
			time.Sleep(200 * time.Millisecond)
			_ = msg.Nak()
		}
	}
}

func (c *Consumer) Process(ctx context.Context, data []byte) error {
	var ev Event
	if err := json.Unmarshal(data, &ev); err != nil || ev.ID == "" {
		c.count("unknown", "poison")
		return errPoison
	}
	handler, ok := c.Handlers[ev.Name]
	if !ok {
		c.count(ev.Name, "ignored")
		return nil
	}
	tx, err := c.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `INSERT INTO inbox (consumer, event_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, c.Name, ev.ID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		c.count(ev.Name, "duplicate")
		return nil
	}
	if err = handler(ctx, tx, ev); err != nil {
		c.count(ev.Name, "failed")
		return err
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	c.count(ev.Name, "applied")
	return nil
}

func (c *Consumer) count(name, result string) {
	if c.Counter != nil {
		c.Counter.WithLabelValues(name, result).Inc()
	}
}
