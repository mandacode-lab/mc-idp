package session

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	sessionport "github.com/mandacode-com/mandacode-idp/internal/port/session"
	"github.com/redis/go-redis/v9"
)

// RefreshTokenStore implements sessionport.RefreshTokenStore using Redis.
type RefreshTokenStore struct {
	client *redis.Client
	ttl    time.Duration
}

// NewRefreshTokenStore creates a new Redis refresh token store.
func NewRefreshTokenStore(client *redis.Client, ttl time.Duration) *RefreshTokenStore {
	return &RefreshTokenStore{
		client: client,
		ttl:    ttl,
	}
}

// Ensure RefreshTokenStore implements sessionport.RefreshTokenStore.
var _ sessionport.RefreshTokenStore = (*RefreshTokenStore)(nil)

// Set stores a refresh token session with the token as key.
func (s *RefreshTokenStore) Set(ctx context.Context, token string, data *sessionport.RefreshSessionData) error {
	key := s.key(token)

	bytes, err := s.serialize(data)
	if err != nil {
		return fmt.Errorf("failed to serialize session data: %w", err)
	}

	if err := s.client.Set(ctx, key, bytes, s.ttl).Err(); err != nil {
		return fmt.Errorf("failed to store session: %w", err)
	}

	return nil
}

// Get retrieves a refresh token session by token.
func (s *RefreshTokenStore) Get(ctx context.Context, token string) (*sessionport.RefreshSessionData, error) {
	key := s.key(token)

	bytes, err := s.client.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	return s.deserialize(bytes)
}

// Del removes a refresh token session.
func (s *RefreshTokenStore) Del(ctx context.Context, token string) error {
	key := s.key(token)
	if err := s.client.Del(ctx, key).Err(); err != nil {
		return fmt.Errorf("failed to delete session: %w", err)
	}
	return nil
}

// key generates the Redis key for a refresh token session.
func (s *RefreshTokenStore) key(token string) string {
	return fmt.Sprintf("refresh:%s", token)
}

// redisSession is the internal representation for JSON serialization.
type redisSession struct {
	Issuer   string   `json:"issuer"`
	Subject  string   `json:"subject"`
	PoolID   string   `json:"pool_id"`
	ClientID string   `json:"client_id"`
	Audience []string `json:"audience"`
	Roles    []string `json:"roles"`
	IssuedAt int64    `json:"issued_at"`
}

// serialize converts RefreshSessionData to JSON bytes.
func (s *RefreshTokenStore) serialize(data *sessionport.RefreshSessionData) ([]byte, error) {
	audiences := make([]string, len(data.Audience))
	for i, a := range data.Audience {
		audiences[i] = a.String()
	}

	roles := make([]string, len(data.Roles))
	for i, r := range data.Roles {
		roles[i] = r.String()
	}

	rs := &redisSession{
		Issuer:   data.Issuer.String(),
		Subject:  data.Subject.String(),
		PoolID:   data.PoolID.String(),
		ClientID: data.ClientID.String(),
		Audience: audiences,
		Roles:    roles,
		IssuedAt: data.IssuedAt.Unix(),
	}

	return json.Marshal(rs)
}

// deserialize converts JSON bytes to RefreshSessionData.
func (s *RefreshTokenStore) deserialize(bytes []byte) (*sessionport.RefreshSessionData, error) {
	var rs redisSession
	if err := json.Unmarshal(bytes, &rs); err != nil {
		return nil, fmt.Errorf("failed to deserialize session: %w", err)
	}

	audiences := make([]domain.Audience, len(rs.Audience))
	for i, a := range rs.Audience {
		aud, err := domain.NewAudience(a)
		if err != nil {
			return nil, fmt.Errorf("invalid audience: %w", err)
		}
		audiences[i] = aud
	}

	roles := make([]user.Role, len(rs.Roles))
	for i, r := range rs.Roles {
		role, err := user.NewRole(r)
		if err != nil {
			return nil, fmt.Errorf("invalid role: %w", err)
		}
		roles[i] = role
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
		Roles:    roles,
		IssuedAt: time.Unix(rs.IssuedAt, 0),
	}, nil
}
