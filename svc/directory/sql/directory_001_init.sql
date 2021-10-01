CREATE TABLE landlords (
    id          text PRIMARY KEY,
    name        text NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE tenants (
    id          text PRIMARY KEY,
    name        text NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE listings (
    id           text PRIMARY KEY,
    landlord_id  text NOT NULL REFERENCES landlords (id),
    title        text NOT NULL,
    city         text NOT NULL,
    street       text NOT NULL,
    kind         text NOT NULL,
    rooms        integer NOT NULL,
    floor        integer NOT NULL,
    rent         integer NOT NULL,
    furnished    boolean NOT NULL,
    about        text NOT NULL,
    seq          bigserial,
    created_at   timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT listings_city CHECK (city IN ('Nicosia', 'Limassol', 'Larnaca', 'Paphos')),
    CONSTRAINT listings_kind CHECK (kind IN ('Flat', 'Studio', 'House')),
    CONSTRAINT listings_rooms CHECK (rooms BETWEEN 1 AND 4 AND (kind <> 'Studio' OR rooms = 1)),
    CONSTRAINT listings_floor CHECK (floor BETWEEN 0 AND 8),
    CONSTRAINT listings_rent CHECK (rent BETWEEN 1 AND 8000)
);

CREATE INDEX listings_by_landlord ON listings (landlord_id, seq);
CREATE INDEX listings_by_search ON listings (city, kind, rent);

CREATE TABLE listing_state (
    listing_id  text PRIMARY KEY REFERENCES listings (id),
    taken       boolean NOT NULL DEFAULT false,
    seq         bigint NOT NULL DEFAULT 0
);

CREATE TABLE rent_changes (
    id           text PRIMARY KEY,
    listing_id   text NOT NULL REFERENCES listings (id),
    landlord_id  text NOT NULL REFERENCES landlords (id),
    was          integer NOT NULL,
    now          integer NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE readings (
    id           text PRIMARY KEY,
    listing_id   text NOT NULL REFERENCES listings (id),
    landlord_id  text NOT NULL REFERENCES landlords (id),
    kind         text NOT NULL CHECK (kind IN ('power', 'water')),
    value        integer NOT NULL CHECK (value BETWEEN 0 AND 99999),
    seq          bigserial,
    created_at   timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT readings_once UNIQUE (listing_id, kind, value)
);

CREATE INDEX readings_by_listing ON readings (listing_id, seq);
