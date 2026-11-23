-- Business days as reporting sees them, fed by business_day_opened/closed.
CREATE TABLE reported_business_days (
    id               uuid PRIMARY KEY,
    organization_id  uuid NOT NULL,
    point_of_sale_id uuid NOT NULL,
    status           text NOT NULL CHECK (status IN ('open', 'closed')),
    opened_by        uuid NOT NULL,
    opened_at        timestamptz NOT NULL,
    closed_by        uuid,
    closed_at        timestamptz
);
CREATE INDEX reported_business_days_latest ON reported_business_days (organization_id, point_of_sale_id, opened_at DESC);

-- Sales now add up by business day instead of calendar date. The calendar-day
-- projection is dropped, not migrated: its rows predate business days.
DROP TABLE daily_sales;
CREATE TABLE daily_sales (
    organization_id   uuid NOT NULL,
    business_day_id   uuid NOT NULL,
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
    PRIMARY KEY (organization_id, business_day_id, departure_id, payment_method)
);

-- Closing documents are now either a register's X close or a day's Z close.
ALTER TABLE cash_close_documents
    ALTER COLUMN cash_session_id DROP NOT NULL,
    ADD COLUMN business_day_id uuid UNIQUE,
    ADD CONSTRAINT cash_close_documents_one_subject CHECK (num_nonnulls(cash_session_id, business_day_id) = 1);
