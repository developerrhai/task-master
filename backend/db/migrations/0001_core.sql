-- +goose Up
CREATE EXTENSION IF NOT EXISTS citext;

-- NULLIF: after SET LOCAL ends, the setting is '' (not NULL) on a pooled connection.
CREATE FUNCTION app_company_id() RETURNS uuid LANGUAGE sql STABLE AS
$$ SELECT NULLIF(current_setting('app.company_id', true), '')::uuid $$;

-- Standard RLS for a company table. Call it in the SAME migration that creates the table.
-- +goose StatementBegin
CREATE FUNCTION app_enable_tenant_rls(tbl regclass) RETURNS void LANGUAGE plpgsql AS $$
BEGIN
  EXECUTE format('ALTER TABLE %s ENABLE ROW LEVEL SECURITY', tbl);
  EXECUTE format('ALTER TABLE %s FORCE ROW LEVEL SECURITY', tbl);
  EXECUTE format('CREATE POLICY tenant_isolation ON %s USING (company_id = app_company_id()) WITH CHECK (company_id = app_company_id())', tbl);
  EXECUTE format('CREATE POLICY owner_access ON %s TO tm_owner USING (true) WITH CHECK (true)', tbl);
  EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON %s TO tm_app', tbl);
END $$;
-- +goose StatementEnd

GRANT USAGE ON SCHEMA public TO tm_app;

-- Global tables (no RLS): the company directory and the Super Admin accounts.
CREATE TABLE companies (
  id         uuid PRIMARY KEY,
  code       text NOT NULL,
  name       text NOT NULL,
  status     text NOT NULL DEFAULT 'active' CHECK (status IN ('active','suspended')),
  max_users  int  NOT NULL DEFAULT 50 CHECK (max_users BETWEEN 1 AND 10000),
  settings   jsonb NOT NULL DEFAULT '{}',
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX companies_code ON companies (lower(code));

CREATE TABLE platform_admins (
  id            uuid PRIMARY KEY,
  email         citext NOT NULL UNIQUE,
  name          text NOT NULL,
  password_hash text NOT NULL,
  failed_logins int NOT NULL DEFAULT 0,
  locked_until  timestamptz,
  created_at    timestamptz NOT NULL DEFAULT now()
);

-- One sign-in session per browser. company_id is NULL for Super Admin sessions.
CREATE TABLE sessions (
  id         uuid PRIMARY KEY,
  user_id    uuid NOT NULL,
  company_id uuid REFERENCES companies(id) ON DELETE CASCADE,
  token_hash text NOT NULL,
  expires_at timestamptz NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX sessions_user ON sessions (user_id);

GRANT SELECT, INSERT, UPDATE ON companies TO tm_app;
GRANT SELECT, UPDATE ON platform_admins TO tm_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON sessions TO tm_app;

CREATE TABLE users (
  id            uuid PRIMARY KEY,
  company_id    uuid NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
  name          text NOT NULL,
  email         citext NOT NULL,
  role          text NOT NULL CHECK (role IN ('admin','manager','engineer')),
  department    text NOT NULL DEFAULT 'Engineering',
  phone         text NOT NULL DEFAULT '',
  notify_email  boolean NOT NULL DEFAULT false,
  status        text NOT NULL DEFAULT 'Active' CHECK (status IN ('Active','Inactive')),
  capacity      float8 NOT NULL DEFAULT 40 CHECK (capacity BETWEEN 0 AND 168),
  password_hash text NOT NULL,
  failed_logins int NOT NULL DEFAULT 0,
  locked_until  timestamptz,
  created_at    timestamptz NOT NULL DEFAULT now(),
  UNIQUE (company_id, id),
  UNIQUE (company_id, email)
);
SELECT app_enable_tenant_rls('users');

-- +goose Down
DROP TABLE users;
DROP TABLE sessions;
DROP TABLE platform_admins;
DROP TABLE companies;
DROP FUNCTION app_enable_tenant_rls(regclass);
DROP FUNCTION app_company_id();
