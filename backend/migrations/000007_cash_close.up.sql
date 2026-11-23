-- Cash count at close. difference = declared - expected (negative: shortage).
ALTER TABLE cash_sessions
    ADD COLUMN expected_amount   bigint,
    ADD COLUMN declared_amount   bigint CHECK (declared_amount >= 0),
    ADD COLUMN difference_amount bigint CHECK (difference_amount = declared_amount - expected_amount),
    ADD CONSTRAINT cash_sessions_amounts_only_when_closed CHECK (
        status = 'closed' OR (expected_amount IS NULL AND declared_amount IS NULL AND difference_amount IS NULL));
