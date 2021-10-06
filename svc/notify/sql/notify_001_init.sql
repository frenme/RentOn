CREATE TABLE notifications (
    id          bigserial PRIMARY KEY,
    person_id   text NOT NULL,
    kind        text NOT NULL,
    text        text NOT NULL,
    event_id    text NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),
    read_at     timestamptz,
    CONSTRAINT notifications_once UNIQUE (event_id, person_id)
);

CREATE INDEX notifications_by_person ON notifications (person_id, id DESC);
