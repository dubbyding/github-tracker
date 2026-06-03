// Package tenancy owns tenants, users, and their memberships.
package tenancy

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Role is a member's role within a tenant.
type Role string

const (
	RoleOwner     Role = "owner"
	RoleAdmin     Role = "admin"
	RoleDeveloper Role = "developer"
)

// User is an authenticated GitHub identity persisted in the system.
type User struct {
	ID           string
	GitHubUserID int64
	Login        string
	Name         string
	Email        string
	AvatarURL    string
}

// Tenant is a company workspace.
type Tenant struct {
	ID       string
	Name     string
	OrgLogin string
}

// Membership ties a user to a tenant with a role. Tenant is populated by
// MembershipsForUser.
type Membership struct {
	UserID   string
	TenantID string
	Role     Role
	Tenant   Tenant
}

// GitHubIdentity is the subset of a GitHub user we persist.
type GitHubIdentity struct {
	ID        int64
	Login     string
	Name      string
	Email     string
	AvatarURL string
}

// ErrNoMembership is returned when a user has no membership in a tenant.
var ErrNoMembership = errors.New("tenancy: no membership")

// ErrUserNotFound is returned when no user matches an id.
var ErrUserNotFound = errors.New("tenancy: user not found")

// Repo is the tenancy data access layer.
type Repo struct {
	pool *pgxpool.Pool
}

// New returns a tenancy repository over the given pool.
func New(pool *pgxpool.Pool) *Repo { return &Repo{pool: pool} }

// UpsertUser inserts or updates a user keyed by GitHub user id.
func (r *Repo) UpsertUser(ctx context.Context, gh GitHubIdentity) (User, error) {
	const q = `
INSERT INTO app_users (github_user_id, login, name, email, avatar_url)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (github_user_id) DO UPDATE SET
    login = EXCLUDED.login,
    name = EXCLUDED.name,
    email = EXCLUDED.email,
    avatar_url = EXCLUDED.avatar_url,
    updated_at = now()
RETURNING id, github_user_id, login, name, email, avatar_url`
	var u User
	err := r.pool.QueryRow(ctx, q, gh.ID, gh.Login, gh.Name, gh.Email, gh.AvatarURL).
		Scan(&u.ID, &u.GitHubUserID, &u.Login, &u.Name, &u.Email, &u.AvatarURL)
	if err != nil {
		return User{}, fmt.Errorf("tenancy: upsert user: %w", err)
	}
	return u, nil
}

// GetUser returns a user by id, or ErrUserNotFound.
func (r *Repo) GetUser(ctx context.Context, id string) (User, error) {
	const q = `SELECT id, github_user_id, login, name, email, avatar_url FROM app_users WHERE id = $1`
	var u User
	err := r.pool.QueryRow(ctx, q, id).
		Scan(&u.ID, &u.GitHubUserID, &u.Login, &u.Name, &u.Email, &u.AvatarURL)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrUserNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("tenancy: get user: %w", err)
	}
	return u, nil
}

// CreateTenant creates a tenant and makes ownerUserID its owner, atomically.
func (r *Repo) CreateTenant(ctx context.Context, name, ownerUserID string) (Tenant, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Tenant{}, fmt.Errorf("tenancy: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var t Tenant
	if err := tx.QueryRow(ctx,
		`INSERT INTO tenants (name) VALUES ($1) RETURNING id, name, COALESCE(org_login, '')`,
		name,
	).Scan(&t.ID, &t.Name, &t.OrgLogin); err != nil {
		return Tenant{}, fmt.Errorf("tenancy: insert tenant: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO memberships (user_id, tenant_id, role) VALUES ($1, $2, 'owner')`,
		ownerUserID, t.ID,
	); err != nil {
		return Tenant{}, fmt.Errorf("tenancy: insert owner membership: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Tenant{}, fmt.Errorf("tenancy: commit: %w", err)
	}
	return t, nil
}

// MembershipsForUser returns the user's memberships with tenant details.
func (r *Repo) MembershipsForUser(ctx context.Context, userID string) ([]Membership, error) {
	const q = `
SELECT m.user_id, m.tenant_id, m.role, t.name, COALESCE(t.org_login, '')
FROM memberships m
JOIN tenants t ON t.id = m.tenant_id
WHERE m.user_id = $1
ORDER BY t.name`
	rows, err := r.pool.Query(ctx, q, userID)
	if err != nil {
		return nil, fmt.Errorf("tenancy: memberships: %w", err)
	}
	defer rows.Close()

	var out []Membership
	for rows.Next() {
		var m Membership
		if err := rows.Scan(&m.UserID, &m.TenantID, &m.Role, &m.Tenant.Name, &m.Tenant.OrgLogin); err != nil {
			return nil, fmt.Errorf("tenancy: scan membership: %w", err)
		}
		m.Tenant.ID = m.TenantID
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("tenancy: rows: %w", err)
	}
	return out, nil
}

// GetMembership returns the user's membership in a tenant, or ErrNoMembership.
// The returned Membership.Tenant is not populated; use MembershipsForUser for that.
func (r *Repo) GetMembership(ctx context.Context, userID, tenantID string) (Membership, error) {
	var m Membership
	err := r.pool.QueryRow(ctx,
		`SELECT user_id, tenant_id, role FROM memberships WHERE user_id = $1 AND tenant_id = $2`,
		userID, tenantID,
	).Scan(&m.UserID, &m.TenantID, &m.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		return Membership{}, ErrNoMembership
	}
	if err != nil {
		return Membership{}, fmt.Errorf("tenancy: get membership: %w", err)
	}
	return m, nil
}
