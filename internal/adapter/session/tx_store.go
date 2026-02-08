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

// transactionStore implements sessionport.AuthTransactionStore using KVStore.
type transactionStore struct {
	client portkvstore.KVStoreClient
	ttl    time.Duration
	prefix string
}

// NewTransactionStore creates a new KVStore transaction store.
func NewTransactionStore(client portkvstore.KVStoreClient, cfg config.UserSession) sessionport.AuthTransactionStore {
	return &transactionStore{
		client: client,
		ttl:    cfg.TTL,
		prefix: cfg.Store.Redis.Prefix,
	}
}

// Save saves an auth transaction to KVStore with TTL.
func (s *transactionStore) Save(ctx context.Context, tx *sessionport.AuthTransaction) error {
	key := s.key(tx.State)

	data, err := s.serialize(tx)
	if err != nil {
		return err
	}

	return s.client.Set(ctx, key, data, s.ttl)
}

// Get retrieves an auth transaction from KVStore by state.
func (s *transactionStore) Get(ctx context.Context, state string) (*sessionport.AuthTransaction, error) {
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

// Delete removes an auth transaction from KVStore.
func (s *transactionStore) Delete(ctx context.Context, state string) error {
	key := s.key(state)
	return s.client.Delete(ctx, key)
}

// key generates the KVStore key for an auth transaction.
func (s *transactionStore) key(state string) string {
	return fmt.Sprintf("%s:tx:%s", s.prefix, state)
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
