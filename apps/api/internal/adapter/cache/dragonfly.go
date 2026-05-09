// Package cache owns Dragonfly-backed distributed authentication state.
package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"aura.local/aura/apps/api/internal/core/identity"
	"aura.local/aura/apps/api/internal/platform/config"

	"github.com/redis/go-redis/v9"
)

// Store stores expiring authentication state in Dragonfly.
type Store struct {
	client *redis.Client
	prefix string
}

// New creates a Dragonfly store and pings it.
func New(ctx context.Context, cfg config.CacheConfig) (*Store, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})
	if err := client.Ping(ctx).Err(); err != nil {
		client.Close()
		return nil, fmt.Errorf("ping cache: %w", err)
	}
	prefix := cfg.KeyPrefix
	if prefix == "" {
		prefix = "aura"
	}
	return &Store{client: client, prefix: strings.TrimSuffix(prefix, ":")}, nil
}

// Close closes the Dragonfly client.
func (s *Store) Close() error {
	return s.client.Close()
}

// AllowEmailCode increments an expiring rate-limit counter.
func (s *Store) AllowEmailCode(ctx context.Context, email, purpose string, limit int, window time.Duration) (bool, error) {
	key := s.key("email-code-rate", purpose, email)
	count, err := s.client.Incr(ctx, key).Result()
	if err != nil {
		return false, err
	}
	if count == 1 {
		if err := s.client.Expire(ctx, key, window).Err(); err != nil {
			return false, err
		}
	}
	return count <= int64(limit), nil
}

// StoreEmailCode stores a hashed verification code.
func (s *Store) StoreEmailCode(ctx context.Context, email, purpose, codeHash string, ttl time.Duration) error {
	return s.client.Set(ctx, s.key("email-code", purpose, email), codeHash, ttl).Err()
}

// ConsumeEmailCode verifies and deletes a code.
func (s *Store) ConsumeEmailCode(ctx context.Context, email, purpose, codeHash string) (bool, error) {
	key := s.key("email-code", purpose, email)
	stored, err := s.client.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !identity.EqualProof(stored, codeHash) {
		return false, nil
	}
	if err := s.client.Del(ctx, key).Err(); err != nil {
		return false, err
	}
	return true, nil
}

// StoreSession stores session hot state.
func (s *Store) StoreSession(ctx context.Context, session identity.AuthSession, ttl time.Duration) error {
	payload, err := json.Marshal(session)
	if err != nil {
		return err
	}
	return s.client.Set(ctx, s.key("session", session.ID), payload, ttl).Err()
}

// DeleteSession deletes session hot state.
func (s *Store) DeleteSession(ctx context.Context, sessionID string) error {
	return s.client.Del(ctx, s.key("session", sessionID)).Err()
}

// StoreOAuthState stores OAuth state and PKCE verifier.
func (s *Store) StoreOAuthState(ctx context.Context, state string, value identity.OAuthState, ttl time.Duration) error {
	payload, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return s.client.Set(ctx, s.key("oauth-state", state), payload, ttl).Err()
}

// TakeOAuthState atomically consumes OAuth state where GETDEL is supported.
func (s *Store) TakeOAuthState(ctx context.Context, state string) (identity.OAuthState, bool, error) {
	raw, err := s.client.GetDel(ctx, s.key("oauth-state", state)).Bytes()
	if errors.Is(err, redis.Nil) {
		return identity.OAuthState{}, false, nil
	}
	if err != nil {
		return identity.OAuthState{}, false, err
	}
	var value identity.OAuthState
	if err := json.Unmarshal(raw, &value); err != nil {
		return identity.OAuthState{}, false, err
	}
	return value, true, nil
}

func (s *Store) key(parts ...string) string {
	return s.prefix + ":" + strings.Join(parts, ":")
}
