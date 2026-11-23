DELETE FROM cash_close_documents WHERE business_day_id IS NOT NULL;
ALTER TABLE cash_close_documents
    DROP CONSTRAINT cash_close_documents_one_subject,
    DROP COLUMN business_day_id,
    ALTER COLUMN cash_session_id SET NOT NULL;

DROP TABLE daily_sales;
CREATE TABLE daily_sales (
    organization_id   uuid NOT NULL,
    business_date     date NOT NULL,
    point_of_sale_id  uuid NOT NULL,
    route_id          uuid NOT NULL,
    departure_id      uuid NOT NULL,
    payment_method    text NOT NULL,
    sales_count       integer NOT NULL CHECK (sales_count > 0),
    passenger_count   integer NOT NULL CHECK (passenger_count > 0),
    total_amount      bigint NOT NULL CHECK (total_amount > 0),
    route_origin      text NOT NULL DEFAULT '',
    route_destination text NOT NULL DEFAULT '',
    departure_at      timestamptz,
    PRIMARY KEY (organization_id, business_date, point_of_sale_id, departure_id, payment_method)
);

DROP TABLE reported_business_days;
