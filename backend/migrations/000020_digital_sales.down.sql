DROP INDEX sales_pending_payment;
DELETE FROM sales WHERE payment_method <> 'cash';
ALTER TABLE sales DROP CONSTRAINT sales_payment_window;
ALTER TABLE sales DROP COLUMN payment_expires_at;
ALTER TABLE sales DROP CONSTRAINT sales_status_check;
ALTER TABLE sales ADD CONSTRAINT sales_status_check CHECK (status IN ('confirmed'));
ALTER TABLE sales DROP CONSTRAINT sales_payment_method_check;
ALTER TABLE sales ADD CONSTRAINT sales_payment_method_check CHECK (payment_method IN ('cash'));
