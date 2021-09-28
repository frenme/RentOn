package fail

import (
	"errors"
	"net/http"
)

type Kind int

const (
	KindInvalid Kind = iota + 1
	KindMissing
	KindDenied
	KindConflict
	KindUnavailable
)

type Error struct {
	Kind Kind
	Msg  string
}

func (e *Error) Error() string {
	return e.Msg
}

func Invalid(msg string) error {
	return &Error{Kind: KindInvalid, Msg: msg}
}

func Missing(msg string) error {
	return &Error{Kind: KindMissing, Msg: msg}
}

func Denied(msg string) error {
	return &Error{Kind: KindDenied, Msg: msg}
}

func Conflict(msg string) error {
	return &Error{Kind: KindConflict, Msg: msg}
}

func Unavailable(msg string) error {
	return &Error{Kind: KindUnavailable, Msg: msg}
}

func Has(err error, kind Kind) bool {
	var e *Error
	return errors.As(err, &e) && e.Kind == kind
}

func Status(err error) (int, string) {
	var e *Error
	if !errors.As(err, &e) {
		return http.StatusInternalServerError, "internal error"
	}
	switch e.Kind {
	case KindInvalid:
		return http.StatusBadRequest, e.Msg
	case KindMissing:
		return http.StatusNotFound, e.Msg
	case KindDenied:
		return http.StatusForbidden, e.Msg
	case KindConflict:
		return http.StatusConflict, e.Msg
	case KindUnavailable:
		return http.StatusServiceUnavailable, e.Msg
	}
	return http.StatusInternalServerError, "internal error"
}
