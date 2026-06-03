// Package session stores opaque user sessions in Redis: a random session id
// maps to a user id with a TTL.
package session

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const keyPrefix = "session:"

// ErrNotFound is returned when a session id is unknown or expired.
var ErrNotFound = errors.New("session: not found")

// Store persists sessions in Redis.
type Store struct {
	client *redis.Client
	ttl    time.Duration
}

// NewStore returns a session store with the given idle TTL.
func NewStore(client *redis.Client, ttl time.Duration) *Store {
	return &Store{client: client, ttl: ttl}
}

// Create makes a new session for userID and returns its opaque id.
func (s *Store) Create(ctx context.Context, userID string) (string, error) {
	id, err := randomID()
	if err != nil {
		return "", err
	}
	if err := s.client.Set(ctx, keyPrefix+id, userID, s.ttl).Err(); err != nil {
		return "", fmt.Errorf("session: create: %w", err)
	}
	return id, nil
}

// UserID returns the user id for a session id, or ErrNotFound.
func (s *Store) UserID(ctx context.Context, id string) (string, error) {
	v, err := s.client.Get(ctx, keyPrefix+id).Result()
	if errors.Is(err, redis.Nil) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("session: get: %w", err)
	}
	return v, nil
}

// Delete removes a session.
func (s *Store) Delete(ctx context.Context, id string) error {
	if err := s.client.Del(ctx, keyPrefix+id).Err(); err != nil {
		return fmt.Errorf("session: delete: %w", err)
	}
	return nil
}

func randomID() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("session: random: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
