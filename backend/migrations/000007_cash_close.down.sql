ALTER TABLE cash_sessions
    DROP CONSTRAINT cash_sessions_amounts_only_when_closed,
    DROP COLUMN difference_amount,
    DROP COLUMN declared_amount,
    DROP COLUMN expected_amount;
