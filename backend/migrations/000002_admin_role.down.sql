-- Disposable environments only. Fails (and changes nothing) while any admin
-- user exists: admins may be referenced by the append-only audit log.
ALTER TABLE sessions DROP CONSTRAINT sessions_user_id_fkey;
ALTER TABLE sessions ADD COLUMN organization_id uuid;
UPDATE sessions s SET organization_id = u.organization_id FROM users u WHERE u.id = s.user_id;
ALTER TABLE sessions ALTER COLUMN organization_id SET NOT NULL;
ALTER TABLE sessions ADD CONSTRAINT sessions_organization_id_user_id_fkey
    FOREIGN KEY (organization_id, user_id) REFERENCES users (organization_id, id);

ALTER TABLE users DROP CONSTRAINT users_organization_only_for_tenant_roles;
ALTER TABLE users DROP CONSTRAINT users_role_check;
ALTER TABLE users ADD CONSTRAINT users_role_check CHECK (role IN ('owner', 'worker'));
ALTER TABLE users ALTER COLUMN organization_id SET NOT NULL;
