-- Yape/Plin sales (wave 2, task 2). Such a sale holds its seats while its
-- payment is pending, up to payment_expires_at; it is confirmed when the
-- provider proves the payment, or expires and releases the seats. It brings
-- no cash: the register's expected cash still sums cash_movements only.
ALTER TABLE sales DROP CONSTRAINT sales_payment_method_check;
ALTER TABLE sales ADD CONSTRAINT sales_payment_method_check CHECK (payment_method IN ('cash', 'yape_plin'));
ALTER TABLE sales DROP CONSTRAINT sales_status_check;
ALTER TABLE sales ADD CONSTRAINT sales_status_check CHECK (status IN ('confirmed', 'pending_payment', 'expired'));
ALTER TABLE sales ADD COLUMN payment_expires_at timestamptz;
-- Cash is confirmed on the spot and never waits; a digital sale always has its window.
ALTER TABLE sales ADD CONSTRAINT sales_payment_window CHECK (
    (payment_method = 'cash') = (payment_expires_at IS NULL)
    AND (payment_method <> 'cash' OR status = 'confirmed'));
CREATE INDEX sales_pending_payment ON sales (payment_expires_at) WHERE status = 'pending_payment';
