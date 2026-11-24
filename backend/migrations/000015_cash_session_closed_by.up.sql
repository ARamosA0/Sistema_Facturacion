-- Who did the X close: the worker who opened the register or, for an
-- abandoned one, an owner. Until now only the opener could close it.
ALTER TABLE cash_sessions ADD COLUMN closed_by uuid;
UPDATE cash_sessions SET closed_by = opened_by WHERE status = 'closed';
