ALTER TABLE organizations DROP COLUMN trade_name, DROP COLUMN fiscal_address, DROP COLUMN department,
    DROP COLUMN province, DROP COLUMN district, DROP COLUMN ubigeo, DROP COLUMN phone, DROP COLUMN contact_email;
DROP INDEX users_dni_per_organization;
ALTER TABLE users DROP CONSTRAINT users_deactivated_at_when_inactive, DROP COLUMN first_name, DROP COLUMN last_name,
    DROP COLUMN dni, DROP COLUMN phone, DROP COLUMN status, DROP COLUMN deactivated_at;
