-- The X close records the register's Yape/Plin sales apart from its cash
-- (wave 2, task 2c): they are sales of the register, not cash to count.
ALTER TABLE cash_sessions ADD COLUMN digital_sales_amount bigint CHECK (digital_sales_amount >= 0);
-- Set at close, like expected_amount; registers closed before Yape/Plin existed had none.
UPDATE cash_sessions SET digital_sales_amount = 0 WHERE status = 'closed';
