package edge

import (
	"context"

	"rent/kit/env"
	"rent/kit/run"
)

func Boot(ctx context.Context, app *run.App) error {
	cfg := Config{PageDir: env.Get("PAGE_DIR", "ui")}
	var err error
	for _, item := range []struct {
		key string
		dst *string
	}{
		{"DIRECTORY_URL", &cfg.Directory}, {"LEASING_URL", &cfg.Leasing},
		{"UPKEEP_URL", &cfg.Upkeep}, {"NOTIFY_URL", &cfg.Notify},
	} {
		if *item.dst, err = env.Must(item.key); err != nil {
			return err
		}
	}
	rate, err := env.Int("RATE_LIMIT", 40)
	if err != nil {
		return err
	}
	if cfg.Burst, err = env.Int("RATE_BURST", 80); err != nil {
		return err
	}
	cfg.Rate = float64(rate)
	edge, err := New(cfg, app.Log, app.Reg)
	if err != nil {
		return err
	}
	return app.Serve(ctx, edge.Handler())
}
