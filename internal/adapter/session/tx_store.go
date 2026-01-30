package session

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/config"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	infraredis "github.com/mandacode-com/mandacode-idp/internal/infra/redis"
	sessionport "github.com/mandacode-com/mandacode-idp/internal/port/session"
	"github.com/redis/go-redis/v9"
)

// transactionStore implements sessionport.AuthTransactionStore using Redis.
type transactionStore struct {
	client *redis.Client
	ttl    time.Duration
}

// NewTransactionStore creates a new Redis transaction store.
func NewTransactionStore(client *infraredis.Client, cfg config.Session) sessionport.AuthTransactionStore {
	return &transactionStore{
		client: client.Client,
		ttl:    cfg.TTL,
	}
}

// Save saves an auth transaction to Redis with TTL.
func (s *transactionStore) Save(ctx context.Context, tx *sessionport.AuthTransaction) error {
	key := s.key(tx.State)

	data, err := s.serialize(tx)
	if err != nil {
		return err
	}

	return s.client.Set(ctx, key, data, s.ttl).Err()
}

// Get retrieves an auth transaction from Redis by state.
func (s *transactionStore) Get(ctx context.Context, state string) (*sessionport.AuthTransaction, error) {
	key := s.key(state)

	data, err := s.client.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, nil // Not found
		}
		return nil, err
	}

	return s.deserialize(data)
}

// Delete removes an auth transaction from Redis.
func (s *transactionStore) Delete(ctx context.Context, state string) error {
	key := s.key(state)
	return s.client.Del(ctx, key).Err()
}

// key generates the Redis key for an auth transaction.
func (s *transactionStore) key(state string) string {
	return fmt.Sprintf("auth:tx:%s", state)
}

// redisTx is the internal representation for JSON serialization.
type redisTx struct {
	PoolID       string  `json:"pool_id"`
	ProviderID   string  `json:"provider_id"`
	ClientID     string  `json:"client_id"`
	State        string  `json:"state"`
	Nonce        string  `json:"nonce"`
	RedirectURI  string  `json:"redirect_uri"`
	CodeVerifier *string `json:"code_verifier,omitempty"`
}

// serialize converts an AuthTransaction to JSON bytes.
func (s *transactionStore) serialize(tx *sessionport.AuthTransaction) ([]byte, error) {
	rtx := &redisTx{
		PoolID:       tx.PoolID.String(),
		ProviderID:   tx.ProviderID.String(),
		ClientID:     tx.ClientID.String(),
		State:        tx.State,
		Nonce:        tx.Nonce,
		RedirectURI:  tx.RedirectURI.String(),
		CodeVerifier: tx.CodeVerifier,
	}

	return json.Marshal(rtx)
}

// deserialize converts JSON bytes to an AuthTransaction.
func (s *transactionStore) deserialize(data []byte) (*sessionport.AuthTransaction, error) {
	var rtx redisTx
	if err := json.Unmarshal(data, &rtx); err != nil {
		return nil, err
	}

	poolID, err := pool.NewPoolID(rtx.PoolID)
	if err != nil {
		return nil, fmt.Errorf("invalid pool ID: %w", err)
	}

	providerID, err := provider.NewProviderID(rtx.ProviderID)
	if err != nil {
		return nil, fmt.Errorf("invalid provider ID: %w", err)
	}

	clientID, err := client.NewClientID(rtx.ClientID)
	if err != nil {
		return nil, fmt.Errorf("invalid client ID: %w", err)
	}

	redirectURI, err := provider.NewRedirectURI(rtx.RedirectURI)
	if err != nil {
		return nil, fmt.Errorf("invalid redirect URI: %w", err)
	}

	return &sessionport.AuthTransaction{
		PoolID:       poolID,
		ProviderID:   providerID,
		ClientID:     clientID,
		State:        rtx.State,
		Nonce:        rtx.Nonce,
		RedirectURI:  redirectURI,
		CodeVerifier: rtx.CodeVerifier,
	}, nil
}
