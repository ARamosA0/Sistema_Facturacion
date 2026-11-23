-- Identity and tenancy schema. Every tenant-owned row carries organization_id;
-- composite foreign keys keep cross-organization references impossible.

CREATE TABLE organizations (
    id          uuid PRIMARY KEY DEFAULT uuidv7(),
    legal_name  text NOT NULL CHECK (btrim(legal_name) <> ''),
    tax_id      text UNIQUE CHECK (tax_id ~ '^[0-9]{11}$'),
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE points_of_sale (
    id              uuid PRIMARY KEY DEFAULT uuidv7(),
    organization_id uuid NOT NULL REFERENCES organizations (id),
    name            text NOT NULL CHECK (btrim(name) <> ''),
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (organization_id, id),
    UNIQUE (organization_id, name)
);

CREATE TABLE users (
    id               uuid PRIMARY KEY DEFAULT uuidv7(),
    organization_id  uuid NOT NULL REFERENCES organizations (id),
    email            text NOT NULL CHECK (email = btrim(email) AND email LIKE '%_@_%'),
    password_hash    text NOT NULL,
    role             text NOT NULL CHECK (role IN ('owner', 'worker')),
    point_of_sale_id uuid,
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now(),
    UNIQUE (organization_id, id),
    -- A worker belongs to exactly one point of sale of its own organization;
    -- owners are organization-wide and have none.
    CONSTRAINT users_point_of_sale_same_org
        FOREIGN KEY (organization_id, point_of_sale_id) REFERENCES points_of_sale (organization_id, id),
    CONSTRAINT users_point_of_sale_only_for_worker
        CHECK ((role = 'worker') = (point_of_sale_id IS NOT NULL))
);
CREATE UNIQUE INDEX users_email_key ON users (lower(email));

CREATE TABLE sessions (
    id              uuid PRIMARY KEY DEFAULT uuidv7(),
    organization_id uuid NOT NULL,
    user_id         uuid NOT NULL,
    token_digest    bytea NOT NULL UNIQUE CHECK (octet_length(token_digest) = 32),
    created_at      timestamptz NOT NULL DEFAULT now(),
    expires_at      timestamptz NOT NULL,
    revoked_at      timestamptz,
    FOREIGN KEY (organization_id, user_id) REFERENCES users (organization_id, id),
    CHECK (expires_at > created_at)
);
CREATE INDEX sessions_user_id_idx ON sessions (user_id);

CREATE TABLE audit_events (
    id              uuid PRIMARY KEY DEFAULT uuidv7(),
    occurred_at     timestamptz NOT NULL DEFAULT clock_timestamp(),
    organization_id uuid REFERENCES organizations (id),
    actor_user_id   uuid REFERENCES users (id),
    action          text NOT NULL CHECK (btrim(action) <> ''),
    resource_type   text NOT NULL CHECK (btrim(resource_type) <> ''),
    resource_id     text,
    request_id      text,
    origin          text NOT NULL CHECK (btrim(origin) <> ''),
    before          jsonb,
    after           jsonb
);
CREATE INDEX audit_events_org_time_idx ON audit_events (organization_id, occurred_at);

CREATE FUNCTION audit_events_reject_change() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'audit_events is append-only' USING ERRCODE = 'insufficient_privilege';
END
$$;

CREATE TRIGGER audit_events_no_update_delete
    BEFORE UPDATE OR DELETE ON audit_events
    FOR EACH ROW EXECUTE FUNCTION audit_events_reject_change();

CREATE TRIGGER audit_events_no_truncate
    BEFORE TRUNCATE ON audit_events
    FOR EACH STATEMENT EXECUTE FUNCTION audit_events_reject_change();
