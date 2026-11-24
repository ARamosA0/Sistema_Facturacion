-- Registers as reporting sees them, fed by cash_session_opened/closed. The X
-- amounts stay null while the register is open.
CREATE TABLE reported_cash_sessions (
    id                uuid PRIMARY KEY,
    organization_id   uuid NOT NULL,
    point_of_sale_id  uuid NOT NULL,
    business_day_id   uuid, -- null for registers opened before business days
    opened_by         uuid NOT NULL,
    opened_at         timestamptz NOT NULL,
    opening_amount    bigint NOT NULL,
    status            text NOT NULL CHECK (status IN ('open', 'closed')),
    closed_by         uuid,
    closed_at         timestamptz,
    cash_sales_amount bigint,
    expected_amount   bigint,
    declared_amount   bigint,
    difference_amount bigint
);
CREATE INDEX reported_cash_sessions_day ON reported_cash_sessions (organization_id, business_day_id, opened_at);
CREATE INDEX reported_cash_sessions_opener ON reported_cash_sessions (organization_id, opened_by, opened_at DESC);

-- A register's sales by departure and payment method, as daily_sales by day.
CREATE TABLE cash_session_sales (
    organization_id   uuid NOT NULL,
    cash_session_id   uuid NOT NULL,
    point_of_sale_id  uuid NOT NULL,
    route_id          uuid NOT NULL,
    departure_id      uuid NOT NULL,
    payment_method    text NOT NULL,
    sales_count       integer NOT NULL CHECK (sales_count > 0),
    passenger_count   integer NOT NULL CHECK (passenger_count > 0),
    total_amount      bigint NOT NULL CHECK (total_amount > 0), -- céntimos
    route_origin      text NOT NULL,
    route_destination text NOT NULL,
    departure_at      timestamptz NOT NULL,
    PRIMARY KEY (organization_id, cash_session_id, departure_id, payment_method)
);

-- Who did each close and when: a worker may download only its latest X and
-- the Z it did while it is its point's latest. Earlier documents stay null.
ALTER TABLE cash_close_documents ADD COLUMN closed_by uuid, ADD COLUMN closed_at timestamptz;
CREATE INDEX cash_close_documents_closer ON cash_close_documents (organization_id, closed_by, closed_at DESC);
CREATE INDEX cash_close_documents_point ON cash_close_documents (organization_id, point_of_sale_id, closed_at DESC);
