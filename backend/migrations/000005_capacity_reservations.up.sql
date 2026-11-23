-- Seats held by each sale. sale_id is the idempotency key: one reservation per
-- sale, kept (released_at set) after a release so a cancelled sale cannot
-- silently take seats again.
CREATE TABLE capacity_reservations (
    sale_id         uuid PRIMARY KEY,
    organization_id uuid NOT NULL,
    departure_id    uuid NOT NULL,
    passengers      integer NOT NULL CHECK (passengers > 0),
    created_at      timestamptz NOT NULL DEFAULT now(),
    released_at     timestamptz,
    CONSTRAINT capacity_reservations_departure_same_org
        FOREIGN KEY (organization_id, departure_id) REFERENCES departures (organization_id, id)
);
