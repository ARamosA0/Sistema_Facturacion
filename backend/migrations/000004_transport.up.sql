-- Transport: routes and their scheduled departures. organization_id has no
-- foreign key to identity tables (module boundary); the composite key keeps
-- every departure on a route of its own organization.

CREATE TABLE routes (
    id              uuid PRIMARY KEY DEFAULT uuidv7(),
    organization_id uuid NOT NULL,
    origin          text NOT NULL CHECK (btrim(origin) <> ''),
    destination     text NOT NULL CHECK (btrim(destination) <> ''),
    created_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (organization_id, id),
    CHECK (lower(origin) <> lower(destination))
);
CREATE UNIQUE INDEX routes_org_origin_destination_key ON routes (organization_id, lower(origin), lower(destination));

CREATE TABLE departures (
    id              uuid PRIMARY KEY DEFAULT uuidv7(),
    organization_id uuid NOT NULL,
    route_id        uuid NOT NULL,
    departure_at    timestamptz NOT NULL,
    fare_amount     bigint NOT NULL CHECK (fare_amount > 0), -- minor units (céntimos)
    currency        text NOT NULL DEFAULT 'PEN' CHECK (currency = 'PEN'),
    capacity        integer NOT NULL CHECK (capacity > 0),
    sold_count      integer NOT NULL DEFAULT 0 CHECK (sold_count >= 0 AND sold_count <= capacity),
    status          text NOT NULL DEFAULT 'scheduled' CHECK (status IN ('scheduled', 'cancelled')),
    created_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (organization_id, id),
    CONSTRAINT departures_route_same_org
        FOREIGN KEY (organization_id, route_id) REFERENCES routes (organization_id, id)
);
CREATE INDEX departures_org_departure_at_idx ON departures (organization_id, departure_at);
