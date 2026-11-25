DROP TRIGGER sales_fiscal_choice_is_fixed ON sales;
DROP FUNCTION sales_fiscal_choice_is_fixed();
ALTER TABLE sales DROP CONSTRAINT sales_fiscal_choice;
ALTER TABLE sales DROP COLUMN customer_name;
ALTER TABLE sales DROP COLUMN customer_document;
ALTER TABLE sales DROP COLUMN fiscal_kind;
DROP TABLE fiscal_settings;
