-- Operational day of a point of sale: opened by hand, closed with the Z close.
-- Every register opened before the Z belongs to that day, even after midnight.
CREATE TABLE business_days (
    id               uuid PRIMARY KEY DEFAULT uuidv7(),
    organization_id  uuid NOT NULL,
    point_of_sale_id uuid NOT NULL,
    status           text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'closed')),
    opened_by        uuid NOT NULL,
    opened_at        timestamptz NOT NULL DEFAULT now(),
    closed_by        uuid,
    closed_at        timestamptz,
    UNIQUE (organization_id, point_of_sale_id, id),
    CHECK ((status = 'closed') = (closed_at IS NOT NULL)),
    CHECK ((closed_at IS NULL) = (closed_by IS NULL))
);
-- A new day opens only after the previous one got its Z.
CREATE UNIQUE INDEX business_days_one_open_per_point
    ON business_days (organization_id, point_of_sale_id) WHERE status = 'open';

-- MATCH SIMPLE: registers opened before this migration keep no day; new ones
-- belong to a day of their own point of sale.
ALTER TABLE cash_sessions
    ADD COLUMN business_day_id uuid,
    ADD CONSTRAINT cash_sessions_business_day_same_point
        FOREIGN KEY (organization_id, point_of_sale_id, business_day_id)
        REFERENCES business_days (organization_id, point_of_sale_id, id);
