CREATE TABLE repairs (
    id           text PRIMARY KEY,
    seq          bigserial,
    listing_id   text NOT NULL,
    tenant_id    text NOT NULL,
    landlord_id  text NOT NULL,
    title        text NOT NULL,
    detail       text NOT NULL,
    status       text NOT NULL CHECK (status IN ('open', 'fixed')),
    created_at   timestamptz NOT NULL DEFAULT now(),
    fixed_at     timestamptz
);

CREATE UNIQUE INDEX repairs_one_open ON repairs (listing_id, tenant_id) WHERE status = 'open';
CREATE INDEX repairs_by_landlord ON repairs (landlord_id, seq);

CREATE TABLE viewings (
    id           text PRIMARY KEY,
    seq          bigserial,
    listing_id   text NOT NULL,
    tenant_id    text NOT NULL,
    landlord_id  text NOT NULL,
    day          text NOT NULL,
    slot         text NOT NULL,
    status       text NOT NULL CHECK (status IN ('asked', 'set', 'missed')),
    created_at   timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX viewings_one_per_tenant ON viewings (listing_id, tenant_id) WHERE status IN ('asked', 'set');
CREATE UNIQUE INDEX viewings_one_per_slot ON viewings (listing_id, day, slot) WHERE status IN ('asked', 'set');
CREATE INDEX viewings_by_landlord ON viewings (landlord_id, seq);

CREATE TABLE tenancies (
    listing_id  text NOT NULL,
    tenant_id   text NOT NULL,
    active      boolean NOT NULL,
    seq         bigint NOT NULL,
    PRIMARY KEY (listing_id, tenant_id)
);
