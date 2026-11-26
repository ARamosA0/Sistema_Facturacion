-- The owner's histories list one day of an organization's documents and charges.
CREATE INDEX fiscal_documents_by_day ON fiscal_documents (organization_id, issued_at);
CREATE INDEX passenger_payment_orders_by_day ON passenger_payment_orders (organization_id, created_at);
