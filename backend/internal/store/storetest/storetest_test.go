package storetest

import (
	"context"
	"testing"
)

func TestFreshAppliesMigrations(t *testing.T) {
	st := Fresh(t) // skips without a DB

	ctx := context.Background()
	for _, table := range []string{"app_users", "tenants", "memberships"} {
		var reg *string
		if err := st.Pool.QueryRow(ctx, "SELECT to_regclass($1)", "public."+table).Scan(&reg); err != nil {
			t.Fatalf("query to_regclass(%s): %v", table, err)
		}
		if reg == nil {
			t.Errorf("table %q does not exist after Fresh", table)
		}
	}

	var n int
	if err := st.Pool.QueryRow(ctx, "SELECT count(*) FROM app_users").Scan(&n); err != nil {
		t.Fatalf("count app_users: %v", err)
	}
	if n != 0 {
		t.Errorf("app_users not empty after Fresh: %d rows", n)
	}
}
