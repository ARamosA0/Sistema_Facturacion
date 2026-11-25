-- Integration credentials (wave 2). A secret is stored sealed: encrypted under
-- its own data key, which the master key wraps (internal/platform/secrets).
-- Domain tables keep only the secret's name, never its value.
CREATE TABLE integration_secrets (
    organization_id uuid NOT NULL REFERENCES organizations (id),
    name            text NOT NULL CHECK (name <> ''),
    wrapped_key     bytea NOT NULL,
    ciphertext      bytea NOT NULL,
    updated_at      timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (organization_id, name)
);

-- The merchant account a point of sale charges Yape/Plin through: its own, or
-- the organization's when point_of_sale_id is NULL.
CREATE TABLE passenger_payment_providers (
    organization_id  uuid NOT NULL REFERENCES organizations (id),
    point_of_sale_id uuid,
    provider         text NOT NULL CHECK (provider <> ''),
    enabled          boolean NOT NULL,
    secret_name      text NOT NULL,
    updated_at       timestamptz NOT NULL DEFAULT now(),
    UNIQUE NULLS NOT DISTINCT (organization_id, point_of_sale_id, provider),
    FOREIGN KEY (organization_id, point_of_sale_id) REFERENCES points_of_sale (organization_id, id),
    FOREIGN KEY (organization_id, secret_name) REFERENCES integration_secrets (organization_id, name)
);
-- One enabled provider per point (or for the organization): a sale never guesses between two.
CREATE UNIQUE INDEX passenger_payment_providers_one_enabled
    ON passenger_payment_providers (organization_id, point_of_sale_id) NULLS NOT DISTINCT
    WHERE enabled;

-- The CPE issuers an organization may submit through, tried in priority order.
CREATE TABLE fiscal_issuers (
    organization_id uuid NOT NULL REFERENCES organizations (id),
    provider        text NOT NULL CHECK (provider <> ''),
    enabled         boolean NOT NULL,
    priority        integer NOT NULL CHECK (priority > 0),
    secret_name     text NOT NULL,
    updated_at      timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (organization_id, provider),
    FOREIGN KEY (organization_id, secret_name) REFERENCES integration_secrets (organization_id, name)
);
