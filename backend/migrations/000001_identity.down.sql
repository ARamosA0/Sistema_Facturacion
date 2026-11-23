-- Removes the whole initial schema, audit log included.
-- Only for disposable environments: never run against data that must be kept.
DROP TABLE audit_events;
DROP FUNCTION audit_events_reject_change();
DROP TABLE sessions;
DROP TABLE users;
DROP TABLE points_of_sale;
DROP TABLE organizations;
