package auth

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/port/auth"
	"github.com/mandacode-com/mandacode-idp/internal/port/rand"
)

type AuthSessionManagerComponent struct {
	authStore auth.AuthTransactionStore
	randGen   rand.Generator
}

func NewAuthSessionManagerComponent(
	authStore auth.AuthTransactionStore,
	randGen rand.Generator,
) *AuthSessionManagerComponent {
	return &AuthSessionManagerComponent{
		authStore: authStore,
		randGen:   randGen,
	}
}

type CreateAuthSessionInput struct {
	PoolID       pool.PoolID
	ProviderID   provider.ProviderID
	ClientID     client.ClientID
	RedirectURI  provider.RedirectURI
	CodeVerifier *string
}

type AuthSessionResult struct {
	State        string
	Nonce        string
	CodeVerifier string
}

func (c *AuthSessionManagerComponent) Create(
	ctx context.Context,
	input CreateAuthSessionInput,
) (*AuthSessionResult, error) {
	state, err := c.randGen.GenerateRandomString(32)
	if err != nil {
		return nil, err
	}

	nonce, err := c.randGen.GenerateRandomString(32)
	if err != nil {
		return nil, err
	}

	tx := &auth.AuthTransaction{
		PoolID:       input.PoolID,
		ProviderID:   input.ProviderID,
		ClientID:     input.ClientID,
		State:        state,
		Nonce:        nonce,
		RedirectURI:  input.RedirectURI,
		CodeVerifier: input.CodeVerifier,
	}

	if err := c.authStore.Save(ctx, tx); err != nil {
		return nil, err
	}

	return &AuthSessionResult{
		State:        state,
		Nonce:        nonce,
		CodeVerifier: *input.CodeVerifier,
	}, nil
}

type GetAndDeleteAuthSessionInput struct {
	State    string
	ClientID client.ClientID
}

func (c *AuthSessionManagerComponent) GetAndDelete(
	ctx context.Context,
	input GetAndDeleteAuthSessionInput,
) (*auth.AuthTransaction, error) {
	// Retrieve auth transaction
	authTx, err := c.authStore.Get(ctx, input.State)
	if err != nil {
		return nil, err
	}
	if authTx == nil {
		return nil, err
	}

	// Ensure auth transaction is deleted after processing
	defer func() {
		_ = c.authStore.Delete(ctx, input.State)
	}()

	// Validate client ID matches
	if authTx.ClientID != input.ClientID {
		return nil, err
	}

	return authTx, nil
}
