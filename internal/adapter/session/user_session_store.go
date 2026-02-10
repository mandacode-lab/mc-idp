package session

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/mandacode-lab/mc-idp/internal/config"
	"github.com/mandacode-lab/mc-idp/internal/domain/client"
	"github.com/mandacode-lab/mc-idp/internal/domain/pool"
	providerdomain "github.com/mandacode-lab/mc-idp/internal/domain/provider"
	"github.com/mandacode-lab/mc-idp/internal/domain/user"

	portkvstore "github.com/mandacode-lab/mc-idp/internal/port/kvstore"
	sessionport "github.com/mandacode-lab/mc-idp/internal/port/session"
)

// userSessionStore implements sessionport.UserSessionStore using KVStore.
type userSessionStore struct {
	client portkvstore.KVStoreClient
	ttl    time.Duration
	prefix string
}

// NewUserSessionStore creates a new Redis user session store.
func NewUserSessionStore(client portkvstore.KVStoreClient, cfg config.UserSession) sessionport.UserSessionStore {
	return &userSessionStore{
		client: client,
		ttl:    cfg.TTL,
		prefix: cfg.Store.Redis.Prefix,
	}
}

// Set stores a user session with the session ID as key.
func (s *userSessionStore) Set(ctx context.Context, sessionID string, data *sessionport.UserSession) error {
	sessionKey := s.key(sessionID)

	bytes, err := s.serialize(data)
	if err != nil {
		return fmt.Errorf("failed to serialize session data: %w", err)
	}

	// Store session data
	if err := s.client.Set(ctx, sessionKey, bytes, s.ttl); err != nil {
		return fmt.Errorf("failed to store session: %w", err)
	}

	// Create refresh token index: refresh token -> session ID
	indexKey := s.refreshTokenKey(data.RefreshToken)
	indexValue := []byte(sessionID)
	if err := s.client.Set(ctx, indexKey, indexValue, s.ttl); err != nil {
		return fmt.Errorf("failed to store refresh token index: %w", err)
	}

	return nil
}

// Get retrieves a user session by session ID.
func (s *userSessionStore) Get(ctx context.Context, sessionID string) (*sessionport.UserSession, error) {
	key := s.key(sessionID)

	bytes, err := s.client.Get(ctx, key)
	if err != nil {
		if err == portkvstore.ErrKeyNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	return s.deserialize(bytes)
}

// Del removes a user session.
func (s *userSessionStore) Del(ctx context.Context, sessionID string) error {
	// First, get the session to retrieve refresh token for index cleanup
	session, err := s.Get(ctx, sessionID)
	if err != nil {
		return fmt.Errorf("failed to get session for deletion: %w", err)
	}
	if session != nil {
		// Delete refresh token index
		indexKey := s.refreshTokenKey(session.RefreshToken)
		_ = s.client.Delete(ctx, indexKey) // Ignore error if index doesn't exist
	}

	// Delete the session itself
	sessionKey := s.key(sessionID)
	if err := s.client.Delete(ctx, sessionKey); err != nil {
		return fmt.Errorf("failed to delete session: %w", err)
	}

	return nil
}

// key generates the KV store key for a user session.
func (s *userSessionStore) key(sessionID string) string {
	return fmt.Sprintf("%s:us:%s", s.prefix, sessionID)
}

// refreshTokenKey generates the KV store key for refresh token index.
func (s *userSessionStore) refreshTokenKey(refreshToken string) string {
	return fmt.Sprintf("%s:rt:%s", s.prefix, refreshToken)
}

// redisSession is the internal representation for JSON serialization.
type redisSession struct {
	SessionID    string   `json:"session_id"`
	RefreshToken string   `json:"refresh_token"`
	Issuer       string   `json:"issuer"`
	Subject       string   `json:"subject"`
	PoolID        string   `json:"pool_id"`
	ProviderID    string   `json:"provider_id"`
	ClientID      string   `json:"client_id"`
	Audience      []string `json:"audience"`
	IssuedAt      int64    `json:"issued_at"`
}

// serialize converts UserSession to JSON bytes.
func (s *userSessionStore) serialize(data *sessionport.UserSession) ([]byte, error) {
	audiences := make([]string, len(data.Audience))
	for i, a := range data.Audience {
		audiences[i] = a.String()
	}

	rs := &redisSession{
		SessionID:    data.SessionID,
		RefreshToken: data.RefreshToken,
		Issuer:       data.Issuer.String(),
		Subject:      data.Subject.String(),
		PoolID:       data.PoolID.String(),
		ProviderID:   data.ProviderID.String(),
		ClientID:     data.ClientID.String(),
		Audience:     audiences,
		IssuedAt:     data.IssuedAt.Unix(),
	}

	return json.Marshal(rs)
}

// deserialize converts JSON bytes to UserSession.
func (s *userSessionStore) deserialize(bytes []byte) (*sessionport.UserSession, error) {
	var rs redisSession
	if err := json.Unmarshal(bytes, &rs); err != nil {
		return nil, fmt.Errorf("failed to deserialize session: %w", err)
	}

	audiences := make([]client.Audience, len(rs.Audience))
	for i, a := range rs.Audience {
		aud, err := client.NewAudience(a)
		if err != nil {
			return nil, fmt.Errorf("invalid audience: %w", err)
		}
		audiences[i] = aud
	}

	issuer, err := pool.NewIssuer(rs.Issuer)
	if err != nil {
		return nil, fmt.Errorf("invalid issuer: %w", err)
	}

	subject, err := user.NewSubject(rs.Subject)
	if err != nil {
		return nil, fmt.Errorf("invalid subject: %w", err)
	}

	poolID, err := pool.NewPoolID(rs.PoolID)
	if err != nil {
		return nil, fmt.Errorf("invalid pool ID: %w", err)
	}

	providerID, err := providerdomain.NewProviderID(rs.ProviderID)
	if err != nil {
		return nil, fmt.Errorf("invalid provider ID: %w", err)
	}

	clientID, err := client.NewClientID(rs.ClientID)
	if err != nil {
		return nil, fmt.Errorf("invalid client ID: %w", err)
	}

	return &sessionport.UserSession{
		SessionID:    rs.SessionID,
		RefreshToken: rs.RefreshToken,
		Issuer:       issuer,
		Subject:      subject,
		PoolID:       poolID,
		ProviderID:   providerID,
		ClientID:     clientID,
		Audience:     audiences,
		IssuedAt:     time.Unix(rs.IssuedAt, 0),
	}, nil
}
