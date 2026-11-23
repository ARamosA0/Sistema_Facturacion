-- Transactional outbox: events are written in the same transaction as the
-- domain change and published afterwards (at least once) by the worker.
-- No foreign keys: each future service owns its outbox in its own schema.
CREATE TABLE outbox_events (
    id              uuid PRIMARY KEY,
    name            text NOT NULL CHECK (btrim(name) <> ''),
    organization_id uuid NOT NULL,
    aggregate_id    uuid NOT NULL,
    occurred_at     timestamptz NOT NULL,
    -- json (not jsonb) keeps the producer's exact bytes for consumers.
    payload         json NOT NULL CHECK (json_typeof(payload) = 'object'),
    correlation_id  text,
    published_at    timestamptz
);
CREATE INDEX outbox_events_pending_idx ON outbox_events (occurred_at, id) WHERE published_at IS NULL;
