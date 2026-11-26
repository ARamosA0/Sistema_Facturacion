-- Platform subscription (wave 2, task 6), with the policy the user approved:
-- plans that limit the points of sale, a 14-day trial, a monthly renewal
-- charged to the stored payment method (the gateway's mandate), 7 days of
-- grace, then «read and pay» only. The status is derived from these facts.
CREATE TABLE subscription_plans (
    id                 uuid PRIMARY KEY,
    name               text NOT NULL UNIQUE CHECK (btrim(name) <> ''),
    price_amount       bigint NOT NULL CHECK (price_amount > 0), -- céntimos per month
    currency           text NOT NULL DEFAULT 'PEN' CHECK (currency = 'PEN'),
    max_points_of_sale integer CHECK (max_points_of_sale > 0), -- NULL: no limit
    active             boolean NOT NULL DEFAULT true,
    created_at         timestamptz NOT NULL DEFAULT now()
);

-- One per organization. paid_through ends the trial or the paid month; the
-- plan chosen is the one the next renewal charges.
CREATE TABLE subscriptions (
    organization_id   uuid PRIMARY KEY REFERENCES organizations (id),
    plan_id           uuid REFERENCES subscription_plans (id),
    trial             boolean NOT NULL DEFAULT true,
    paid_through      timestamptz NOT NULL,
    gateway           text,
    mandate_reference text,
    next_charge_at    timestamptz,
    updated_at        timestamptz NOT NULL DEFAULT now(),
    CHECK ((gateway IS NULL) = (mandate_reference IS NULL)),
    CHECK (next_charge_at IS NULL OR (plan_id IS NOT NULL AND mandate_reference IS NOT NULL))
);
CREATE INDEX subscriptions_due ON subscriptions (next_charge_at) WHERE next_charge_at IS NOT NULL;

INSERT INTO subscriptions (organization_id, paid_through) SELECT id, now() + interval '14 days' FROM organizations;

CREATE FUNCTION subscriptions_start_trial() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    INSERT INTO subscriptions (organization_id, paid_through) VALUES (NEW.id, now() + interval '14 days');
    RETURN NEW;
END $$;
CREATE TRIGGER organizations_start_trial AFTER INSERT ON organizations
    FOR EACH ROW EXECUTE FUNCTION subscriptions_start_trial();

-- An owner's checkout: the gateway's signed callback names it to deliver the mandate.
CREATE TABLE subscription_checkouts (
    id              uuid PRIMARY KEY,
    organization_id uuid NOT NULL REFERENCES organizations (id),
    gateway         text NOT NULL,
    created_by      uuid NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    completed_at    timestamptz
);

-- Every verified callback, once per gateway event.
CREATE TABLE subscription_webhooks (
    gateway     text NOT NULL,
    event_id    text NOT NULL CHECK (event_id <> ''),
    checkout_id uuid NOT NULL REFERENCES subscription_checkouts (id),
    body        bytea NOT NULL,
    received_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (gateway, event_id)
);

-- One invoice per month charged. It exists before the gateway is called; each
-- charge uses the key id:attempts, so a lost answer is asked again with the
-- same key and only a decline moves to the next one.
CREATE TABLE subscription_invoices (
    id               uuid PRIMARY KEY,
    organization_id  uuid NOT NULL REFERENCES organizations (id),
    plan_id          uuid NOT NULL REFERENCES subscription_plans (id),
    amount           bigint NOT NULL CHECK (amount > 0),
    currency         text NOT NULL CHECK (currency = 'PEN'),
    status           text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'paid')),
    attempts         integer NOT NULL DEFAULT 0, -- declined charges
    charge_reference text,
    period_start     timestamptz,
    period_end       timestamptz,
    paid_at          timestamptz,
    created_at       timestamptz NOT NULL DEFAULT now(),
    CHECK ((status = 'paid') = (paid_at IS NOT NULL AND period_start IS NOT NULL AND period_end IS NOT NULL AND charge_reference IS NOT NULL))
);
CREATE UNIQUE INDEX subscription_invoices_one_open ON subscription_invoices (organization_id) WHERE status = 'open';
CREATE INDEX subscription_invoices_by_organization ON subscription_invoices (organization_id, created_at);
