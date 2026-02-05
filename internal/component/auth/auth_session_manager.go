package auth

import (
	"context"

	"github.com/mandacode-lab/mc-idp/internal/domain/client"
	"github.com/mandacode-lab/mc-idp/internal/domain/pool"
	"github.com/mandacode-lab/mc-idp/internal/domain/provider"
	"github.com/mandacode-lab/mc-idp/internal/port/rand"
	"github.com/mandacode-lab/mc-idp/internal/port/session"
)

type GetAndDeleteAuthSessionInput struct {
	State    string
	ClientID client.ClientID
}

type AuthSessionManagerComponent interface {
	Create(ctx context.Context, input CreateAuthSessionInput) (*AuthSessionResult, error)
	GetAndDelete(ctx context.Context, input GetAndDeleteAuthSessionInput) (*session.AuthTransaction, error)
}

type authSessionManagerComponent struct {
	authStore session.AuthTransactionStore
	randGen   rand.Generator
}

func NewAuthSessionManagerComponent(
	authStore session.AuthTransactionStore,
	randGen rand.Generator,
) AuthSessionManagerComponent {
	return &authSessionManagerComponent{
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

func (c *authSessionManagerComponent) Create(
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

	tx := &session.AuthTransaction{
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

	codeVerifier := ""
	if input.CodeVerifier != nil {
		codeVerifier = *input.CodeVerifier
	}

	return &AuthSessionResult{
		State:        state,
		Nonce:        nonce,
		CodeVerifier: codeVerifier,
	}, nil
}

func (c *authSessionManagerComponent) GetAndDelete(
	ctx context.Context,
	input GetAndDeleteAuthSessionInput,
) (*session.AuthTransaction, error) {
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
