-- Fiscal choice on sales (wave 2, task 3). Whether a point's sales carry a
-- document choice: the organization's setting (point_of_sale_id NULL), which
-- a point of sale may override. Without any row, issuance is off.
CREATE TABLE fiscal_settings (
    organization_id  uuid NOT NULL REFERENCES organizations (id),
    point_of_sale_id uuid,
    issue_enabled    boolean NOT NULL,
    updated_at       timestamptz NOT NULL DEFAULT now(),
    UNIQUE NULLS NOT DISTINCT (organization_id, point_of_sale_id),
    FOREIGN KEY (organization_id, point_of_sale_id) REFERENCES points_of_sale (organization_id, id)
);

-- The choice as the worker took it at the sale: a boleta names the passenger's
-- DNI; a factura, the customer's RUC and legal name. It never changes afterwards.
ALTER TABLE sales ADD COLUMN fiscal_kind text CHECK (fiscal_kind IN ('boleta', 'factura'));
ALTER TABLE sales ADD COLUMN customer_document text;
ALTER TABLE sales ADD COLUMN customer_name text;
ALTER TABLE sales ADD CONSTRAINT sales_fiscal_choice CHECK (
    (fiscal_kind IS NULL AND customer_document IS NULL AND customer_name IS NULL)
    OR (fiscal_kind = 'boleta' AND customer_document ~ '^[0-9]{8}$')
    OR (fiscal_kind = 'factura' AND customer_document ~ '^[0-9]{11}$' AND btrim(coalesce(customer_name, '')) <> ''));

CREATE FUNCTION sales_fiscal_choice_is_fixed() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF (NEW.fiscal_kind, NEW.customer_document, NEW.customer_name)
        IS DISTINCT FROM (OLD.fiscal_kind, OLD.customer_document, OLD.customer_name) THEN
        RAISE EXCEPTION 'a sale''s fiscal choice cannot change' USING ERRCODE = 'check_violation';
    END IF;
    RETURN NEW;
END $$;
CREATE TRIGGER sales_fiscal_choice_is_fixed BEFORE UPDATE ON sales
    FOR EACH ROW EXECUTE FUNCTION sales_fiscal_choice_is_fixed();
