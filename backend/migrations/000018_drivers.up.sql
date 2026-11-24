-- Drivers of an organization's buses. They are not platform users: no
-- account, no sign-in. A departure may carry several drivers.
CREATE TABLE drivers (
    id                 uuid PRIMARY KEY DEFAULT uuidv7(),
    organization_id    uuid NOT NULL,
    first_name         text NOT NULL CHECK (btrim(first_name) <> ''),
    last_name          text NOT NULL CHECK (btrim(last_name) <> ''),
    dni                text NOT NULL CHECK (dni ~ '^[0-9]{8}$'),
    license_number     text NOT NULL CHECK (btrim(license_number) <> ''),
    license_category   text NOT NULL CHECK (license_category IN ('A-I', 'A-IIa', 'A-IIb', 'A-IIIa', 'A-IIIb', 'A-IIIc')),
    license_expires_on date NOT NULL,
    phone              text NOT NULL CHECK (btrim(phone) <> ''),
    active             boolean NOT NULL DEFAULT true,
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now(),
    UNIQUE (organization_id, id),
    UNIQUE (organization_id, dni)
);

CREATE TABLE departure_drivers (
    organization_id uuid NOT NULL,
    departure_id    uuid NOT NULL,
    driver_id       uuid NOT NULL,
    PRIMARY KEY (departure_id, driver_id),
    FOREIGN KEY (organization_id, departure_id) REFERENCES departures (organization_id, id),
    FOREIGN KEY (organization_id, driver_id) REFERENCES drivers (organization_id, id)
);
CREATE INDEX departure_drivers_driver ON departure_drivers (driver_id);
