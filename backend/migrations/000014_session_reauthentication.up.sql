-- A session remembers when its user last confirmed the password (admins need
-- a recent one to read sales) and how many confirmations failed in a row.
ALTER TABLE sessions
    ADD COLUMN reauthenticated_at timestamptz,
    ADD COLUMN failed_reauthentications integer NOT NULL DEFAULT 0 CHECK (failed_reauthentications >= 0);
