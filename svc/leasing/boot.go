package leasing

import (
	"context"

	"rent/kit/env"
	"rent/kit/events"
	"rent/kit/run"
	"rent/kit/store"
	"rent/kit/web"
	"rent/svc/directory"
)

func Boot(ctx context.Context, app *run.App) error {
	dsn, err := env.Must("DATABASE_URL")
	if err != nil {
		return err
	}
	natsURL, err := env.Must("NATS_URL")
	if err != nil {
		return err
	}
	directoryURL, err := env.Must("DIRECTORY_URL")
	if err != nil {
		return err
	}
	db, err := store.Open(ctx, dsn)
	if err != nil {
		return err
	}
	defer db.Close()
	if err = store.Migrate(ctx, db, events.Migrations(), Migrations()); err != nil {
		return err
	}
	bus, err := events.Connect(ctx, natsURL, app.Name, env.Get("EVENT_PREFIX", "rent"), app.Log)
	if err != nil {
		return err
	}
	defer bus.Close()

	svc := NewService(db, directory.NewClient(directoryURL))
	consumer := &events.Consumer{
		DB: db, Bus: bus, Name: app.Name, Log: app.Log, Handlers: svc.Handlers(),
		Counter: events.NewCounter(app.Reg, app.Name),
	}
	relay := &events.Relay{DB: db, Pub: bus, Log: app.Log}
	router := web.NewRouter(web.Options{
		Service: app.Name, Log: app.Log, Reg: app.Reg,
		Checks: []web.Check{
			{Name: "database", Fn: db.PingContext},
			{Name: "bus", Fn: func(context.Context) error { return bus.Healthy() }},
		},
	})
	NewAPI(svc).Routes(router)
	return app.Serve(ctx, router, relay.Run, consumer.Run)
}
