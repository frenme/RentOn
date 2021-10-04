package directory

import (
	"context"
	"net/url"
	"time"

	"rent/kit/rpc"
)

type Client struct {
	rpc *rpc.Client
}

func NewClient(base string) *Client {
	return &Client{rpc: rpc.New("directory", base, 3*time.Second)}
}

func (c *Client) get(ctx context.Context, kind, id string, out interface{}) error {
	return c.rpc.Get(ctx, "/internal/"+kind+"/"+url.PathEscape(id), nil, out)
}

func (c *Client) Landlord(ctx context.Context, id string) (Person, error) {
	var p Person
	return p, c.get(ctx, "landlords", id, &p)
}

func (c *Client) Tenant(ctx context.Context, id string) (Person, error) {
	var p Person
	return p, c.get(ctx, "tenants", id, &p)
}

func (c *Client) Person(ctx context.Context, id string) (Person, error) {
	var p Person
	return p, c.get(ctx, "people", id, &p)
}

func (c *Client) Listing(ctx context.Context, id string) (Listing, error) {
	var l Listing
	return l, c.get(ctx, "listings", id, &l)
}
