CREATE TABLE requests (
    id           text PRIMARY KEY,
    seq          bigserial,
    listing_id   text NOT NULL,
    title        text NOT NULL,
    city         text NOT NULL,
    street       text NOT NULL,
    kind         text NOT NULL,
    rooms        integer NOT NULL,
    floor        integer NOT NULL,
    rent         integer NOT NULL,
    furnished    boolean NOT NULL,
    tenant_id    text NOT NULL,
    tenant_name  text NOT NULL,
    landlord_id  text NOT NULL,
    note         text NOT NULL,
    move_in      text NOT NULL,
    status       text NOT NULL CHECK (status IN ('pending', 'accepted', 'declined', 'withdrawn')),
    created_at   timestamptz NOT NULL DEFAULT now(),
    decided_at   timestamptz
);

CREATE UNIQUE INDEX requests_one_pending ON requests (tenant_id, listing_id) WHERE status = 'pending';
CREATE INDEX requests_by_tenant ON requests (tenant_id, seq);
CREATE INDEX requests_by_landlord ON requests (landlord_id, seq);
CREATE INDEX requests_waiting ON requests (listing_id) WHERE status = 'pending';

CREATE TABLE holds (
    listing_id   text PRIMARY KEY,
    request_id   text NOT NULL UNIQUE REFERENCES requests (id),
    tenant_id    text NOT NULL,
    landlord_id  text NOT NULL,
    since        timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE leases (
    id           text PRIMARY KEY,
    seq          bigserial,
    request_id   text NOT NULL UNIQUE REFERENCES requests (id),
    listing_id   text NOT NULL,
    title        text NOT NULL,
    tenant_id    text NOT NULL,
    landlord_id  text NOT NULL,
    months       integer NOT NULL CHECK (months BETWEEN 1 AND 12),
    rent         integer NOT NULL,
    deposit      integer NOT NULL CHECK (deposit >= 0),
    move_in      text NOT NULL,
    status       text NOT NULL CHECK (status IN ('active', 'notice', 'ended')),
    keys         boolean NOT NULL DEFAULT false,
    created_at   timestamptz NOT NULL DEFAULT now(),
    ended_at     timestamptz
);

CREATE UNIQUE INDEX leases_one_live ON leases (listing_id) WHERE status <> 'ended';
CREATE INDEX leases_by_tenant ON leases (tenant_id, seq);
CREATE INDEX leases_by_landlord ON leases (landlord_id, seq);

CREATE TABLE bills (
    id          text PRIMARY KEY,
    seq         bigserial,
    lease_id    text NOT NULL REFERENCES leases (id),
    month       text NOT NULL,
    amount      integer NOT NULL CHECK (amount > 0),
    paid        boolean NOT NULL DEFAULT false,
    paid_at     timestamptz,
    created_at  timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT bills_once UNIQUE (lease_id, month)
);

CREATE TABLE inspections (
    id           text PRIMARY KEY,
    lease_id     text NOT NULL UNIQUE REFERENCES leases (id),
    landlord_id  text NOT NULL,
    note         text NOT NULL,
    ok           boolean NOT NULL,
    updated_at   timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE open_repairs (
    repair_id   text PRIMARY KEY,
    listing_id  text NOT NULL,
    open        boolean NOT NULL,
    seq         bigint NOT NULL
);

CREATE INDEX open_repairs_by_listing ON open_repairs (listing_id) WHERE open;
