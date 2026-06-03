package tenancy_test

import (
	"context"
	"errors"
	"testing"

	"github.com/xuno/github-tracker/backend/internal/store/storetest"
	"github.com/xuno/github-tracker/backend/internal/tenancy"
)

func TestUpsertUserAndTenant(t *testing.T) {
	st := storetest.Fresh(t) // skips without DB
	repo := tenancy.New(st.Pool)
	ctx := context.Background()

	u, err := repo.UpsertUser(ctx, tenancy.GitHubIdentity{
		ID: 42, Login: "octocat", Name: "Octo Cat", Email: "octo@example.com", AvatarURL: "http://a/x.png",
	})
	if err != nil {
		t.Fatalf("UpsertUser insert: %v", err)
	}
	if u.ID == "" || u.GitHubUserID != 42 || u.Login != "octocat" {
		t.Fatalf("unexpected user: %+v", u)
	}

	u2, err := repo.UpsertUser(ctx, tenancy.GitHubIdentity{ID: 42, Login: "octocat2"})
	if err != nil {
		t.Fatalf("UpsertUser update: %v", err)
	}
	if u2.ID != u.ID {
		t.Errorf("upsert changed id: %s != %s", u2.ID, u.ID)
	}
	if u2.Login != "octocat2" {
		t.Errorf("login not updated: %q", u2.Login)
	}

	tn, err := repo.CreateTenant(ctx, "Acme", u.ID)
	if err != nil {
		t.Fatalf("CreateTenant: %v", err)
	}
	if tn.ID == "" || tn.Name != "Acme" {
		t.Fatalf("unexpected tenant: %+v", tn)
	}

	ms, err := repo.MembershipsForUser(ctx, u.ID)
	if err != nil {
		t.Fatalf("MembershipsForUser: %v", err)
	}
	if len(ms) != 1 || ms[0].TenantID != tn.ID || ms[0].Role != tenancy.RoleOwner {
		t.Fatalf("unexpected memberships: %+v", ms)
	}
	if ms[0].Tenant.Name != "Acme" {
		t.Errorf("tenant name not joined: %q", ms[0].Tenant.Name)
	}

	got, err := repo.GetMembership(ctx, u.ID, tn.ID)
	if err != nil {
		t.Fatalf("GetMembership: %v", err)
	}
	if got.Role != tenancy.RoleOwner {
		t.Errorf("role = %q, want owner", got.Role)
	}

	if _, err := repo.GetMembership(ctx, u.ID, "00000000-0000-0000-0000-000000000000"); !errors.Is(err, tenancy.ErrNoMembership) {
		t.Errorf("expected ErrNoMembership, got %v", err)
	}
}

func TestCreateTenantRollsBackWithoutOwner(t *testing.T) {
	st := storetest.Fresh(t)
	repo := tenancy.New(st.Pool)
	ctx := context.Background()

	// Nonexistent owner -> membership FK fails -> whole tx rolls back.
	if _, err := repo.CreateTenant(ctx, "Ghost", "00000000-0000-0000-0000-000000000000"); err == nil {
		t.Fatal("expected error creating tenant with nonexistent owner")
	}
	var n int
	if err := st.Pool.QueryRow(ctx, "SELECT count(*) FROM tenants WHERE name = 'Ghost'").Scan(&n); err != nil {
		t.Fatalf("count tenants: %v", err)
	}
	if n != 0 {
		t.Errorf("orphan tenant left after rollback: %d", n)
	}
}

func TestMembershipsForUserEmpty(t *testing.T) {
	st := storetest.Fresh(t)
	repo := tenancy.New(st.Pool)
	ctx := context.Background()

	u, err := repo.UpsertUser(ctx, tenancy.GitHubIdentity{ID: 7, Login: "lonely"})
	if err != nil {
		t.Fatalf("UpsertUser: %v", err)
	}
	ms, err := repo.MembershipsForUser(ctx, u.ID)
	if err != nil {
		t.Fatalf("MembershipsForUser: %v", err)
	}
	if len(ms) != 0 {
		t.Errorf("expected no memberships, got %d", len(ms))
	}
}

func TestGetUser(t *testing.T) {
	st := storetest.Fresh(t)
	repo := tenancy.New(st.Pool)
	ctx := context.Background()

	created, err := repo.UpsertUser(ctx, tenancy.GitHubIdentity{ID: 99, Login: "neo", Name: "Neo"})
	if err != nil {
		t.Fatalf("UpsertUser: %v", err)
	}

	got, err := repo.GetUser(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetUser: %v", err)
	}
	if got.ID != created.ID || got.Login != "neo" || got.GitHubUserID != 99 {
		t.Errorf("unexpected user: %+v", got)
	}

	if _, err := repo.GetUser(ctx, "00000000-0000-0000-0000-000000000000"); !errors.Is(err, tenancy.ErrUserNotFound) {
		t.Errorf("expected ErrUserNotFound, got %v", err)
	}
}
