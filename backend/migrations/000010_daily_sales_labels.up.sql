-- Route and departure labels copied from sale_confirmed, so reports show them
-- without reading transport tables. Rows projected before this migration keep
-- empty labels.
ALTER TABLE daily_sales
    ADD COLUMN route_origin      text NOT NULL DEFAULT '',
    ADD COLUMN route_destination text NOT NULL DEFAULT '',
    ADD COLUMN departure_at      timestamptz;
