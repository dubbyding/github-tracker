# Data Models

> Persistent data models for github-tracker. Phase 2a complete: tenancy entities are live.

## Persistence layer

- **PostgreSQL** — pgx/v5 pool. SQL migrations in `backend/migrations/` (golang-migrate); run with `make migrate-up`.
- **Redis** — go-redis/v9 client. Sessions live in Redis, not Postgres (see below).

---

## `app_users`

Authenticated GitHub identities persisted at first login.

| Column | Type | Constraints |
|--------|------|-------------|
| `id` | `uuid` | PK, `DEFAULT gen_random_uuid()` |
| `github_user_id` | `bigint` | NOT NULL, UNIQUE |
| `login` | `text` | NOT NULL |
| `name` | `text` | NOT NULL DEFAULT `''` |
| `email` | `text` | NOT NULL DEFAULT `''` |
| `avatar_url` | `text` | NOT NULL DEFAULT `''` |
| `created_at` | `timestamptz` | NOT NULL DEFAULT `now()` |
| `updated_at` | `timestamptz` | NOT NULL DEFAULT `now()` |

**Relationships:** referenced by `memberships.user_id` (ON DELETE CASCADE).

**Migration:** `000002_tenancy.up.sql`

---

## `tenants`

A company workspace. Represents a GitHub App installation (org or user account).

| Column | Type | Constraints |
|--------|------|-------------|
| `id` | `uuid` | PK, `DEFAULT gen_random_uuid()` |
| `name` | `text` | NOT NULL |
| `github_installation_id` | `bigint` | UNIQUE, nullable |
| `org_login` | `text` | nullable |
| `created_at` | `timestamptz` | NOT NULL DEFAULT `now()` |

**Relationships:** referenced by `memberships.tenant_id` (ON DELETE CASCADE).

**Migration:** `000002_tenancy.up.sql`

---

## `memberships`

Joins a user to a tenant with a role.

| Column | Type | Constraints |
|--------|------|-------------|
| `user_id` | `uuid` | NOT NULL, FK → `app_users(id)` ON DELETE CASCADE |
| `tenant_id` | `uuid` | NOT NULL, FK → `tenants(id)` ON DELETE CASCADE |
| `role` | `text` | NOT NULL, CHECK (`'owner'`, `'admin'`, `'developer'`) |
| `created_at` | `timestamptz` | NOT NULL DEFAULT `now()` |

**Primary key:** composite `(user_id, tenant_id)`.

**Indexes:** `idx_memberships_tenant ON memberships (tenant_id)` (supports tenant-scoped member lookups).

**Migration:** `000002_tenancy.up.sql`

---

## Sessions (Redis, not Postgres)

Sessions are **not** stored in Postgres. They live in Redis as:

```
session:<opaque-id>  →  <user-id (uuid string)>
```

- Key prefix: `session:` (see `internal/session`)
- Value: user id as a plain string
- TTL: configurable at `session.NewStore(client, ttl)` creation time; sliding expiry is **not** automatic — callers must refresh if needed
- `ErrNotFound` is returned when the key is absent or expired

---

## Future entities (later phases)

The following entities are planned but not yet designed or migrated:

- **repositories** — tracked GitHub repos per tenant
- **projects** — groupings of repos / workflow context
- **flow / merge events** — GitHub webhook payloads ingested via the queue
- **propagation records** — cross-repo dependency-propagation history
