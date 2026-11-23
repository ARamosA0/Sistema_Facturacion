-- Events each consumer already applied: at-least-once delivery, exactly-once effect.
CREATE TABLE processed_events (
    consumer     text NOT NULL,
    event_id     uuid NOT NULL,
    processed_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (consumer, event_id)
);

-- Reporting read projection fed by sale_confirmed; reporting never reads the
-- sales tables. business_date is the Peru calendar day of the sale.
CREATE TABLE daily_sales (
    organization_id  uuid NOT NULL,
    business_date    date NOT NULL,
    point_of_sale_id uuid NOT NULL,
    route_id         uuid NOT NULL,
    departure_id     uuid NOT NULL,
    payment_method   text NOT NULL,
    sales_count      integer NOT NULL CHECK (sales_count > 0),
    passenger_count  integer NOT NULL CHECK (passenger_count > 0),
    total_amount     bigint NOT NULL CHECK (total_amount > 0), -- céntimos
    PRIMARY KEY (organization_id, business_date, point_of_sale_id, departure_id, payment_method)
);
