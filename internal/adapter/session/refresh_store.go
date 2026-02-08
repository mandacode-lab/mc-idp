package session

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/mandacode-lab/mc-idp/internal/config"
	"github.com/mandacode-lab/mc-idp/internal/domain/client"
	"github.com/mandacode-lab/mc-idp/internal/domain/pool"
	"github.com/mandacode-lab/mc-idp/internal/domain/user"

	portkvstore "github.com/mandacode-lab/mc-idp/internal/port/kvstore"
	sessionport "github.com/mandacode-lab/mc-idp/internal/port/session"
)

// refreshTokenStore implements sessionport.RefreshTokenStore using KVStore.
type refreshTokenStore struct {
	client portkvstore.KVStoreClient
	ttl    time.Duration
	prefix string
}

// NewRefreshTokenStore creates a new Redis refresh token store.
func NewRefreshTokenStore(client portkvstore.KVStoreClient, cfg config.AuthSession) sessionport.RefreshTokenStore {
	return &refreshTokenStore{
		client: client,
		ttl:    cfg.TTL,
		prefix: cfg.Store.Redis.Prefix,
	}
}

// Set stores a refresh token session with the token as key.
func (s *refreshTokenStore) Set(ctx context.Context, token string, data *sessionport.RefreshSessionData) error {
	key := s.key(token)

	bytes, err := s.serialize(data)
	if err != nil {
		return fmt.Errorf("failed to serialize session data: %w", err)
	}

	if err := s.client.Set(ctx, key, bytes, s.ttl); err != nil {
		return fmt.Errorf("failed to store session: %w", err)
	}

	return nil
}

// Get retrieves a refresh token session by token.
func (s *refreshTokenStore) Get(ctx context.Context, token string) (*sessionport.RefreshSessionData, error) {
	key := s.key(token)

	bytes, err := s.client.Get(ctx, key)
	if err != nil {
		if err == portkvstore.ErrKeyNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	return s.deserialize(bytes)
}

// Del removes a refresh token session.
func (s *refreshTokenStore) Del(ctx context.Context, token string) error {
	key := s.key(token)
	if err := s.client.Delete(ctx, key); err != nil {
		return fmt.Errorf("failed to delete session: %w", err)
	}
	return nil
}

// key generates the KV store key for a refresh token session.
func (s *refreshTokenStore) key(token string) string {
	return fmt.Sprintf("%s:%s", s.prefix, token)
}

// redisSession is the internal representation for JSON serialization.
type redisSession struct {
	Issuer   string   `json:"issuer"`
	Subject  string   `json:"subject"`
	PoolID   string   `json:"pool_id"`
	ClientID string   `json:"client_id"`
	Audience []string `json:"audience"`
	IssuedAt int64    `json:"issued_at"`
}

// serialize converts RefreshSessionData to JSON bytes.
func (s *refreshTokenStore) serialize(data *sessionport.RefreshSessionData) ([]byte, error) {
	audiences := make([]string, len(data.Audience))
	for i, a := range data.Audience {
		audiences[i] = a.String()
	}

	rs := &redisSession{
		Issuer:   data.Issuer.String(),
		Subject:  data.Subject.String(),
		PoolID:   data.PoolID.String(),
		ClientID: data.ClientID.String(),
		Audience: audiences,
		IssuedAt: data.IssuedAt.Unix(),
	}

	return json.Marshal(rs)
}

// deserialize converts JSON bytes to RefreshSessionData.
func (s *refreshTokenStore) deserialize(bytes []byte) (*sessionport.RefreshSessionData, error) {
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

	clientID, err := client.NewClientID(rs.ClientID)
	if err != nil {
		return nil, fmt.Errorf("invalid client ID: %w", err)
	}

	return &sessionport.RefreshSessionData{
		Issuer:   issuer,
		Subject:  subject,
		PoolID:   poolID,
		ClientID: clientID,
		Audience: audiences,
		IssuedAt: time.Unix(rs.IssuedAt, 0),
	}, nil
}
