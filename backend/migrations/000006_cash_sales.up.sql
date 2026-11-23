-- Sales and cash. point_of_sale_id, opened_by, seller_id and departure_id
-- belong to other modules, so they carry no foreign keys (module boundary).

CREATE TABLE cash_sessions (
    id               uuid PRIMARY KEY DEFAULT uuidv7(),
    organization_id  uuid NOT NULL,
    point_of_sale_id uuid NOT NULL,
    opened_by        uuid NOT NULL,
    opening_amount   bigint NOT NULL CHECK (opening_amount >= 0), -- céntimos
    currency         text NOT NULL DEFAULT 'PEN' CHECK (currency = 'PEN'),
    status           text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'closed')),
    opened_at        timestamptz NOT NULL DEFAULT now(),
    closed_at        timestamptz,
    UNIQUE (organization_id, id),
    CHECK ((status = 'closed') = (closed_at IS NOT NULL))
);
-- One logical cash register per point of sale for now: one open session.
CREATE UNIQUE INDEX cash_sessions_one_open_per_point
    ON cash_sessions (organization_id, point_of_sale_id) WHERE status = 'open';

CREATE TABLE sales (
    id               uuid PRIMARY KEY, -- also the capacity reservation key
    organization_id  uuid NOT NULL,
    cash_session_id  uuid NOT NULL,
    point_of_sale_id uuid NOT NULL,
    seller_id        uuid NOT NULL,
    departure_id     uuid NOT NULL,
    passenger_count  integer NOT NULL CHECK (passenger_count > 0),
    unit_fare_amount bigint NOT NULL CHECK (unit_fare_amount > 0),
    total_amount     bigint NOT NULL CHECK (total_amount = unit_fare_amount * passenger_count),
    currency         text NOT NULL CHECK (currency = 'PEN'),
    payment_method   text NOT NULL CHECK (payment_method IN ('cash')),
    status           text NOT NULL DEFAULT 'confirmed' CHECK (status IN ('confirmed')),
    idempotency_key  text NOT NULL CHECK (length(idempotency_key) BETWEEN 1 AND 128),
    created_at       timestamptz NOT NULL DEFAULT now(),
    UNIQUE (organization_id, id),
    UNIQUE (organization_id, idempotency_key),
    CONSTRAINT sales_cash_session_same_org
        FOREIGN KEY (organization_id, cash_session_id) REFERENCES cash_sessions (organization_id, id)
);

CREATE TABLE cash_movements (
    id              uuid PRIMARY KEY DEFAULT uuidv7(),
    organization_id uuid NOT NULL,
    cash_session_id uuid NOT NULL,
    sale_id         uuid UNIQUE, -- at most one movement per sale
    kind            text NOT NULL CHECK (kind IN ('sale')),
    amount          bigint NOT NULL CHECK (amount > 0), -- céntimos received
    created_at      timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT cash_movements_session_same_org
        FOREIGN KEY (organization_id, cash_session_id) REFERENCES cash_sessions (organization_id, id),
    CONSTRAINT cash_movements_sale_same_org
        FOREIGN KEY (organization_id, sale_id) REFERENCES sales (organization_id, id)
);
