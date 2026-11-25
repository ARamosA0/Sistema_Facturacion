-- Yape/Plin payment orders (wave 2, task 2): one per digital sale, charged
-- through the merchant account (secret_name) its point of sale used. The
-- provider's callback is verified with that same account's credentials.
CREATE TABLE passenger_payment_orders (
    id                 uuid PRIMARY KEY,
    organization_id    uuid NOT NULL REFERENCES organizations (id),
    sale_id            uuid NOT NULL, -- salescash's sale: read through contracts, not joined
    point_of_sale_id   uuid NOT NULL,
    provider           text NOT NULL,
    secret_name        text NOT NULL,
    provider_reference text NOT NULL,
    amount             bigint NOT NULL CHECK (amount > 0), -- céntimos
    currency           text NOT NULL CHECK (currency = 'PEN'),
    status             text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'paid', 'paid_after_expiry')),
    expires_at         timestamptz NOT NULL,
    payment_url        text NOT NULL,
    qr_data            text NOT NULL,
    created_at         timestamptz NOT NULL DEFAULT now(),
    paid_at            timestamptz,
    UNIQUE (organization_id, sale_id),
    UNIQUE (provider, provider_reference),
    CHECK ((status = 'pending') = (paid_at IS NULL)),
    FOREIGN KEY (organization_id, secret_name) REFERENCES integration_secrets (organization_id, name)
);

-- Every verified callback, once per provider event: the evidence of what the
-- provider said. A forged callback is never stored.
CREATE TABLE passenger_payment_webhooks (
    provider    text NOT NULL,
    event_id    text NOT NULL CHECK (event_id <> ''),
    order_id    uuid NOT NULL REFERENCES passenger_payment_orders (id),
    outcome     text NOT NULL CHECK (outcome IN ('accepted', 'rejected')),
    body        bytea NOT NULL,
    received_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (provider, event_id)
);
