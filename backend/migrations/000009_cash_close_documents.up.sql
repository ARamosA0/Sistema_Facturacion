-- Closing documents the worker built from the cash_session_closed snapshot and
-- stored in S3. A row exists only once the file is stored.
CREATE TABLE cash_close_documents (
    id               uuid PRIMARY KEY DEFAULT uuidv7(),
    organization_id  uuid NOT NULL,
    cash_session_id  uuid NOT NULL UNIQUE,
    point_of_sale_id uuid NOT NULL,
    object_key       text NOT NULL CHECK (btrim(object_key) <> ''),
    created_at       timestamptz NOT NULL DEFAULT now()
);
