CREATE TABLE app_users (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    github_user_id bigint NOT NULL UNIQUE,
    login          text NOT NULL,
    name           text NOT NULL DEFAULT '',
    email          text NOT NULL DEFAULT '',
    avatar_url     text NOT NULL DEFAULT '',
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE tenants (
    id                     uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name                   text NOT NULL,
    github_installation_id bigint UNIQUE,
    org_login              text,
    created_at             timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE memberships (
    user_id    uuid NOT NULL REFERENCES app_users(id) ON DELETE CASCADE,
    tenant_id  uuid NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    role       text NOT NULL CHECK (role IN ('owner','admin','developer')),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, tenant_id)
);

CREATE INDEX idx_memberships_tenant ON memberships (tenant_id);
