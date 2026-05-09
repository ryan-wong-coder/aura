package cache

import (
	"context"
	"sync"
	"time"

	"aura.local/aura/apps/api/internal/core/identity"
)

// MemoryStore is a test-friendly in-memory HotStore.
type MemoryStore struct {
	mu     sync.Mutex
	values map[string]memoryValue
}

type memoryValue struct {
	value any
	exp   time.Time
}

// NewMemoryStore creates an in-memory hot store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{values: make(map[string]memoryValue)}
}

// AllowEmailCode implements a permissive in-memory rate limiter for tests.
func (s *MemoryStore) AllowEmailCode(ctx context.Context, email, purpose string, limit int, window time.Duration) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := "rate:" + purpose + ":" + email
	value := s.get(key)
	count, _ := value.(int)
	count++
	s.values[key] = memoryValue{value: count, exp: time.Now().Add(window)}
	return count <= limit, nil
}

// StoreEmailCode stores an email-code hash.
func (s *MemoryStore) StoreEmailCode(ctx context.Context, email, purpose, codeHash string, ttl time.Duration) error {
	s.set("code:"+purpose+":"+email, codeHash, ttl)
	return nil
}

// ConsumeEmailCode consumes an email-code hash.
func (s *MemoryStore) ConsumeEmailCode(ctx context.Context, email, purpose, codeHash string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := "code:" + purpose + ":" + email
	value, ok := s.getLocked(key).(string)
	if !ok || !identity.EqualProof(value, codeHash) {
		return false, nil
	}
	delete(s.values, key)
	return true, nil
}

// StoreSession stores a session.
func (s *MemoryStore) StoreSession(ctx context.Context, session identity.AuthSession, ttl time.Duration) error {
	s.set("session:"+session.ID, session, ttl)
	return nil
}

// DeleteSession deletes a session.
func (s *MemoryStore) DeleteSession(ctx context.Context, sessionID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.values, "session:"+sessionID)
	return nil
}

// StoreOAuthState stores OAuth state.
func (s *MemoryStore) StoreOAuthState(ctx context.Context, state string, value identity.OAuthState, ttl time.Duration) error {
	s.set("oauth:"+state, value, ttl)
	return nil
}

// TakeOAuthState consumes OAuth state.
func (s *MemoryStore) TakeOAuthState(ctx context.Context, state string) (identity.OAuthState, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := "oauth:" + state
	value, ok := s.getLocked(key).(identity.OAuthState)
	if !ok {
		return identity.OAuthState{}, false, nil
	}
	delete(s.values, key)
	return value, true, nil
}

func (s *MemoryStore) set(key string, value any, ttl time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.values[key] = memoryValue{value: value, exp: time.Now().Add(ttl)}
}

func (s *MemoryStore) get(key string) any {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.getLocked(key)
}

func (s *MemoryStore) getLocked(key string) any {
	value, ok := s.values[key]
	if !ok || time.Now().After(value.exp) {
		delete(s.values, key)
		return nil
	}
	return value.value
}
