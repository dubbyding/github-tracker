// Package queue owns the Redis client used for the webhook queue, idempotency
// keys, and cached tokens/sessions.
package queue

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

// Queue wraps a Redis client.
type Queue struct {
	Client *redis.Client
}

// New parses a redis URL, connects, and verifies connectivity.
func New(ctx context.Context, url string) (*Queue, error) {
	opt, err := redis.ParseURL(url)
	if err != nil {
		return nil, fmt.Errorf("queue: parse url: %w", err)
	}
	client := redis.NewClient(opt)
	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("queue: ping: %w", err)
	}
	return &Queue{Client: client}, nil
}

// Ping verifies Redis is reachable.
func (q *Queue) Ping(ctx context.Context) error {
	return q.Client.Ping(ctx).Err()
}

// Close releases the client.
func (q *Queue) Close() error {
	return q.Client.Close()
}
