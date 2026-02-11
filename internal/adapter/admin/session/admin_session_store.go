package session

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	adminsessionport "github.com/mandacode-lab/mc-idp/internal/port/admin/session"
	portkvstore "github.com/mandacode-lab/mc-idp/internal/port/kvstore"
)

// adminSessionStore implements adminsessionport.AdminSessionStore using KVStore.
type adminSessionStore struct {
	client portkvstore.KVStoreClient
	ttl    time.Duration
	prefix string
}

// NewAdminSessionStore creates a new KVStore admin session store.
func NewAdminSessionStore(client portkvstore.KVStoreClient, ttl time.Duration, prefix string) adminsessionport.AdminSessionStore {
	return &adminSessionStore{
		client: client,
		ttl:    ttl,
		prefix: prefix,
	}
}

// Set saves an admin session to KVStore with TTL.
func (s *adminSessionStore) Set(ctx context.Context, sessionID string, data *adminsessionport.AdminSession) error {
	key := s.key(sessionID)

	serialized, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to serialize admin session: %w", err)
	}

	return s.client.Set(ctx, key, serialized, s.ttl)
}

// Get retrieves an admin session from KVStore by sessionID.
func (s *adminSessionStore) Get(ctx context.Context, sessionID string) (*adminsessionport.AdminSession, error) {
	key := s.key(sessionID)

	data, err := s.client.Get(ctx, key)
	if err != nil {
		if err == portkvstore.ErrKeyNotFound {
			return nil, nil // Not found
		}
		return nil, err
	}

	var session adminsessionport.AdminSession
	if err := json.Unmarshal(data, &session); err != nil {
		return nil, fmt.Errorf("failed to deserialize admin session: %w", err)
	}

	return &session, nil
}

// Del removes an admin session from KVStore.
func (s *adminSessionStore) Del(ctx context.Context, sessionID string) error {
	key := s.key(sessionID)
	return s.client.Delete(ctx, key)
}

// key generates the KVStore key for an admin session.
func (s *adminSessionStore) key(sessionID string) string {
	return fmt.Sprintf("%s:admin:%s", s.prefix, sessionID)
}
