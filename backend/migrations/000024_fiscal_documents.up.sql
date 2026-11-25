-- CPE documents (wave 2, task 4). Each point of sale has one series per kind,
-- B001/F001 for the first point that issues, B002/F002 for the next.
CREATE TABLE fiscal_series (
    organization_id  uuid NOT NULL REFERENCES organizations (id),
    point_of_sale_id uuid NOT NULL,
    kind             text NOT NULL CHECK (kind IN ('boleta', 'factura')),
    series           text NOT NULL CHECK (series ~ '^[BF][0-9]{3}$'),
    next_number      bigint NOT NULL DEFAULT 1 CHECK (next_number BETWEEN 1 AND 100000000),
    PRIMARY KEY (organization_id, point_of_sale_id, kind),
    UNIQUE (organization_id, series)
);

-- One document per sale with a fiscal choice. Its series, number and
-- idempotency key are fixed before any issuer is tried and never change: a
-- failover submits the same document. Only an accepted one has its files.
CREATE TABLE fiscal_documents (
    id                uuid PRIMARY KEY,
    organization_id   uuid NOT NULL REFERENCES organizations (id),
    sale_id           uuid NOT NULL,
    point_of_sale_id  uuid NOT NULL,
    kind              text NOT NULL CHECK (kind IN ('boleta', 'factura')),
    series            text NOT NULL,
    number            bigint NOT NULL,
    idempotency_key   text NOT NULL UNIQUE,
    customer_document text NOT NULL,
    customer_name     text,
    total_amount      bigint NOT NULL CHECK (total_amount > 0),
    currency          text NOT NULL CHECK (currency = 'PEN'),
    issued_at         timestamptz NOT NULL,
    status            text NOT NULL DEFAULT 'pending_issue'
        CHECK (status IN ('pending_issue', 'retry_scheduled', 'accepted', 'rejected')),
    attempts          integer NOT NULL DEFAULT 0,
    next_attempt_at   timestamptz NOT NULL DEFAULT now(),
    accepted_by       text,
    rejection_reason  text,
    xml_key           text,
    cdr_key           text,
    pdf_key           text,
    UNIQUE (organization_id, sale_id),
    UNIQUE (organization_id, series, number),
    CHECK ((status = 'accepted') = (accepted_by IS NOT NULL AND xml_key IS NOT NULL AND cdr_key IS NOT NULL AND pdf_key IS NOT NULL))
);
CREATE INDEX fiscal_documents_due ON fiscal_documents (next_attempt_at) WHERE status IN ('pending_issue', 'retry_scheduled');

-- The provider trail: a submission is recorded as sent before it leaves, so a
-- crash or a timeout never forgets an issuer that may have the document.
CREATE TABLE fiscal_document_attempts (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    document_id  uuid NOT NULL REFERENCES fiscal_documents (id),
    provider     text NOT NULL,
    outcome      text NOT NULL CHECK (outcome IN ('sent', 'not_sent', 'not_received', 'accepted', 'rejected')),
    request_hash text NOT NULL,
    at           timestamptz NOT NULL DEFAULT now()
);
