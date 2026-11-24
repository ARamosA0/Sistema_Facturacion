-- Personal data of owners and workers, optional so existing users stay valid;
-- the forms require it. created_at is the hire date.
ALTER TABLE users
    ADD COLUMN first_name     text CHECK (btrim(first_name) <> ''),
    ADD COLUMN last_name      text CHECK (btrim(last_name) <> ''),
    ADD COLUMN dni            text CHECK (dni ~ '^[0-9]{8}$'),
    ADD COLUMN phone          text CHECK (btrim(phone) <> ''),
    ADD COLUMN status         text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive')),
    ADD COLUMN deactivated_at timestamptz,
    ADD CONSTRAINT users_deactivated_at_when_inactive CHECK ((status = 'inactive') = (deactivated_at IS NOT NULL));
CREATE UNIQUE INDEX users_dni_per_organization ON users (organization_id, dni) WHERE dni IS NOT NULL;

-- The organization's commercial and contact data. Legal name and RUC exist already.
ALTER TABLE organizations
    ADD COLUMN trade_name     text,
    ADD COLUMN fiscal_address text,
    ADD COLUMN department     text,
    ADD COLUMN province       text,
    ADD COLUMN district       text,
    ADD COLUMN ubigeo         text CHECK (ubigeo ~ '^[0-9]{6}$'),
    ADD COLUMN phone          text,
    ADD COLUMN contact_email  text;
