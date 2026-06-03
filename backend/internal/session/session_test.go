package session

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func testClient(t *testing.T) *redis.Client {
	t.Helper()
	url := os.Getenv("REDIS_URL")
	if url == "" {
		t.Skip("REDIS_URL not set; skipping session integration test")
	}
	opt, err := redis.ParseURL(url)
	if err != nil {
		t.Fatalf("parse REDIS_URL: %v", err)
	}
	c := redis.NewClient(opt)
	t.Cleanup(func() { _ = c.Close() })
	return c
}

func TestSessionLifecycle(t *testing.T) {
	c := testClient(t)
	s := NewStore(c, time.Minute)
	ctx := context.Background()

	id, err := s.Create(ctx, "user-123")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if id == "" {
		t.Fatal("empty session id")
	}

	uid, err := s.UserID(ctx, id)
	if err != nil {
		t.Fatalf("UserID: %v", err)
	}
	if uid != "user-123" {
		t.Errorf("UserID = %q, want user-123", uid)
	}

	if err := s.Delete(ctx, id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := s.UserID(ctx, id); err != ErrNotFound {
		t.Errorf("after delete: err = %v, want ErrNotFound", err)
	}
}

func TestUnknownSession(t *testing.T) {
	c := testClient(t)
	s := NewStore(c, time.Minute)
	if _, err := s.UserID(context.Background(), "nope"); err != ErrNotFound {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestRandomIDUnique(t *testing.T) {
	a, err := randomID()
	if err != nil {
		t.Fatalf("randomID: %v", err)
	}
	b, err := randomID()
	if err != nil {
		t.Fatalf("randomID: %v", err)
	}
	if a == b {
		t.Error("randomID returned duplicate values")
	}
	if len(a) < 40 {
		t.Errorf("randomID too short: %d chars", len(a))
	}
}
