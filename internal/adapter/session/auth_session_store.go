package session

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/mandacode-lab/mc-idp/internal/config"
	"github.com/mandacode-lab/mc-idp/internal/domain/client"
	"github.com/mandacode-lab/mc-idp/internal/domain/pool"
	"github.com/mandacode-lab/mc-idp/internal/domain/provider"
	portkvstore "github.com/mandacode-lab/mc-idp/internal/port/kvstore"
	sessionport "github.com/mandacode-lab/mc-idp/internal/port/session"
)

// authSessionStore implements sessionport.AuthSessionStore using KVStore.
type authSessionStore struct {
	client portkvstore.KVStoreClient
	ttl    time.Duration
	prefix string
}

// NewAuthSessionStore creates a new KVStore auth session store.
func NewAuthSessionStore(client portkvstore.KVStoreClient, cfg config.AuthSession) sessionport.AuthSessionStore {
	return &authSessionStore{
		client: client,
		ttl:    cfg.TTL,
		prefix: cfg.Store.Redis.Prefix,
	}
}

// Save saves an auth session to KVStore with TTL.
func (s *authSessionStore) Save(ctx context.Context, tx *sessionport.AuthSession) error {
	key := s.key(tx.State)

	data, err := s.serialize(tx)
	if err != nil {
		return err
	}

	return s.client.Set(ctx, key, data, s.ttl)
}

// Get retrieves an auth session from KVStore by state.
func (s *authSessionStore) Get(ctx context.Context, state string) (*sessionport.AuthSession, error) {
	key := s.key(state)

	data, err := s.client.Get(ctx, key)
	if err != nil {
		if err == portkvstore.ErrKeyNotFound {
			return nil, nil // Not found
		}
		return nil, err
	}

	return s.deserialize(data)
}

// Delete removes an auth session from KVStore.
func (s *authSessionStore) Delete(ctx context.Context, state string) error {
	key := s.key(state)
	return s.client.Delete(ctx, key)
}

// key generates the KVStore key for an auth session.
func (s *authSessionStore) key(state string) string {
	return fmt.Sprintf("%s:as:%s", s.prefix, state)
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

// serialize converts an AuthSession to JSON bytes.
func (s *authSessionStore) serialize(tx *sessionport.AuthSession) ([]byte, error) {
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

// deserialize converts JSON bytes to an AuthSession.
func (s *authSessionStore) deserialize(data []byte) (*sessionport.AuthSession, error) {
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

	return &sessionport.AuthSession{
		PoolID:       poolID,
		ProviderID:   providerID,
		ClientID:     clientID,
		State:        rtx.State,
		Nonce:        rtx.Nonce,
		RedirectURI:  redirectURI,
		CodeVerifier: rtx.CodeVerifier,
	}, nil
}
