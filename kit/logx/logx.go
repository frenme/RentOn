package logx

import (
	"io"
	"os"
	"time"

	"github.com/rs/zerolog"
)

func New(service string) zerolog.Logger {
	return Build(service, os.Stdout, os.Getenv("LOG_LEVEL"))
}

func Build(service string, out io.Writer, level string) zerolog.Logger {
	zerolog.TimeFieldFormat = time.RFC3339Nano
	parsed, err := zerolog.ParseLevel(level)
	if err != nil || level == "" {
		parsed = zerolog.InfoLevel
	}
	return zerolog.New(out).Level(parsed).With().Timestamp().Str("service", service).Logger()
}

func Nop() zerolog.Logger {
	return zerolog.Nop()
}
