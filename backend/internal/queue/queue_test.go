package queue

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestNewAndPing(t *testing.T) {
	url := os.Getenv("REDIS_URL")
	if url == "" {
		t.Skip("REDIS_URL not set; skipping integration test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	q, err := New(ctx, url)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer q.Close()

	if err := q.Ping(ctx); err != nil {
		t.Fatalf("Ping: %v", err)
	}
}

func TestNewBadURL(t *testing.T) {
	ctx := context.Background()
	if _, err := New(ctx, "not-a-redis-url"); err == nil {
		t.Fatal("expected parse error, got nil")
	}
}
