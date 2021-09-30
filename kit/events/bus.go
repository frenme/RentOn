package events

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/rs/zerolog"
)

type Bus struct {
	nc     *nats.Conn
	js     nats.JetStreamContext
	prefix string
	stream string
	log    zerolog.Logger
}

func Connect(ctx context.Context, url, name, prefix string, log zerolog.Logger) (*Bus, error) {
	if prefix == "" {
		prefix = "rent"
	}
	deadline := time.Now().Add(30 * time.Second)
	var nc *nats.Conn
	var err error
	for {
		nc, err = nats.Connect(url, nats.Name(name), nats.MaxReconnects(-1), nats.ReconnectWait(time.Second), nats.Timeout(3*time.Second))
		if err == nil {
			break
		}
		if time.Now().After(deadline) || ctx.Err() != nil {
			return nil, fmt.Errorf("nats is not reachable: %w", err)
		}
		time.Sleep(500 * time.Millisecond)
	}
	js, err := nc.JetStream()
	if err != nil {
		nc.Close()
		return nil, err
	}
	bus := &Bus{nc: nc, js: js, prefix: prefix, stream: strings.ToUpper(prefix), log: log}
	if err = bus.ensureStream(); err != nil {
		nc.Close()
		return nil, err
	}
	return bus, nil
}

func (b *Bus) ensureStream() error {
	if _, err := b.js.StreamInfo(b.stream); err == nil {
		return nil
	}
	_, err := b.js.AddStream(&nats.StreamConfig{
		Name:       b.stream,
		Subjects:   []string{b.prefix + ".>"},
		Retention:  nats.LimitsPolicy,
		Storage:    nats.FileStorage,
		MaxAge:     72 * time.Hour,
		Duplicates: 10 * time.Minute,
	})
	if err != nil {
		if _, infoErr := b.js.StreamInfo(b.stream); infoErr == nil {
			return nil
		}
		return err
	}
	return nil
}

func (b *Bus) Subject(name string) string {
	return b.prefix + "." + name
}

func (b *Bus) Publish(ctx context.Context, name, msgID string, data []byte) error {
	_, err := b.js.Publish(b.Subject(name), data, nats.MsgId(msgID), nats.Context(ctx))
	return err
}

func (b *Bus) Healthy() error {
	if b.nc.Status() != nats.CONNECTED {
		return errors.New("nats is not connected")
	}
	return nil
}

func (b *Bus) Close() {
	_ = b.nc.Drain()
}

func (b *Bus) Drop() {
	_ = b.js.DeleteStream(b.stream)
	b.nc.Close()
}

func (b *Bus) Listen(group, name string, handle func(msg *nats.Msg)) (*nats.Subscription, error) {
	durable := group + "-" + strings.ReplaceAll(name, ".", "-")
	return b.js.QueueSubscribe(b.Subject(name), durable, handle,
		nats.Durable(durable),
		nats.ManualAck(),
		nats.AckExplicit(),
		nats.DeliverAll(),
		nats.MaxDeliver(12),
		nats.AckWait(20*time.Second),
	)
}
