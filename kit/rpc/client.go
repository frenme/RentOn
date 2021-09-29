package rpc

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"rent/kit/fail"
	"rent/kit/web"
)

type Client struct {
	name    string
	base    string
	http    *http.Client
	breaker *Breaker
	retries int
}

func New(name, base string, timeout time.Duration) *Client {
	return &Client{
		name:    name,
		base:    strings.TrimRight(base, "/"),
		http:    &http.Client{Timeout: timeout},
		breaker: NewBreaker(5, 10*time.Second),
		retries: 2,
	}
}

func (c *Client) Base() string {
	return c.base
}

func (c *Client) Get(ctx context.Context, path string, query url.Values, out interface{}) error {
	target := c.base + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	var err error
	for attempt := 0; attempt <= c.retries; attempt++ {
		err = c.do(ctx, http.MethodGet, target, out)
		if !fail.Has(err, fail.KindUnavailable) || ctx.Err() != nil || c.breaker.Open() {
			return err
		}
		time.Sleep(time.Duration(attempt+1) * 40 * time.Millisecond)
	}
	return err
}

func (c *Client) do(ctx context.Context, method, target string, out interface{}) error {
	if !c.breaker.Allow() {
		return fail.Unavailable(c.name + " is unavailable")
	}
	req, err := http.NewRequestWithContext(ctx, method, target, nil)
	if err != nil {
		return err
	}
	if id := web.RequestID(ctx); id != "" {
		req.Header.Set("X-Request-Id", id)
	}
	res, err := c.http.Do(req)
	if err != nil {
		c.breaker.Failure()
		return fail.Unavailable(c.name + " is unavailable")
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		c.breaker.Failure()
		return fail.Unavailable(c.name + " is unavailable")
	}
	if res.StatusCode >= 500 {
		c.breaker.Failure()
		return fail.Unavailable(c.name + " is unavailable")
	}
	c.breaker.Success()
	if res.StatusCode >= 400 {
		return remote(res.StatusCode, body)
	}
	if out == nil {
		return nil
	}
	if err = json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("%s sent a bad reply: %w", c.name, err)
	}
	return nil
}

func remote(status int, body []byte) error {
	var reply struct {
		Error string `json:"error"`
	}
	_ = json.Unmarshal(body, &reply)
	if reply.Error == "" {
		reply.Error = http.StatusText(status)
	}
	switch status {
	case http.StatusNotFound:
		return fail.Missing(reply.Error)
	case http.StatusForbidden:
		return fail.Denied(reply.Error)
	case http.StatusConflict:
		return fail.Conflict(reply.Error)
	}
	return fail.Invalid(reply.Error)
}
