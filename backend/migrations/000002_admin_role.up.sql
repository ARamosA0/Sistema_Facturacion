-- Platform admin: belongs to no organization and may act on all of them.
-- Every admin action on an organization must be recorded in audit_events.

ALTER TABLE users ALTER COLUMN organization_id DROP NOT NULL;

ALTER TABLE users DROP CONSTRAINT users_role_check;
ALTER TABLE users ADD CONSTRAINT users_role_check
    CHECK (role IN ('admin', 'owner', 'worker'));

-- Admins have no organization; owners and workers always have one.
ALTER TABLE users ADD CONSTRAINT users_organization_only_for_tenant_roles
    CHECK ((role = 'admin') = (organization_id IS NULL));

-- A session's organization is derived from its user. Keeping a copy would be
-- NULL for admins, and a NULL in the composite foreign key would leave
-- user_id unchecked.
ALTER TABLE sessions DROP COLUMN organization_id;
ALTER TABLE sessions ADD CONSTRAINT sessions_user_id_fkey
    FOREIGN KEY (user_id) REFERENCES users (id);
