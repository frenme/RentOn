package web

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"rent/kit/fail"
)

type ctxKey int

const requestIDKey ctxKey = 1

func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey, id)
}

func RequestID(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey).(string)
	return id
}

type Handler func(w http.ResponseWriter, r *http.Request) error

func H(fn Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := fn(w, r); err != nil {
			Fail(w, err)
		}
	}
}

func JSON(w http.ResponseWriter, status int, value interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func Fail(w http.ResponseWriter, err error) {
	status, msg := fail.Status(err)
	JSON(w, status, map[string]string{"error": msg})
}

func Decode(w http.ResponseWriter, r *http.Request, dst interface{}) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(dst); err != nil {
		return fail.Invalid("bad json")
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return fail.Invalid("bad json")
	}
	return nil
}

func List(w http.ResponseWriter, key string, rows interface{}) {
	JSON(w, http.StatusOK, map[string]interface{}{key: rows})
}
