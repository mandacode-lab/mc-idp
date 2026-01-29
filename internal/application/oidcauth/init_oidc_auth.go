package oidcauth

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/component/auth"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type InitOIDCAuthCmd struct {
	ClientID    client.ClientID
	PoolID      pool.PoolID
	ProviderID  provider.ProviderID
	RedirectURI provider.RedirectURI
}

type InitOIDCAuthResult struct {
	State string
	Nonce string
}

type InitOIDCAuthService interface {
	Execute(ctx context.Context, cmd InitOIDCAuthCmd) (*InitOIDCAuthResult, error)
}

type initOIDCAuthService struct {
	authSessionManager *auth.AuthSessionManagerComponent
}

func NewInitOIDCAuthService(
	authSessionManager *auth.AuthSessionManagerComponent,
) InitOIDCAuthService {
	return &initOIDCAuthService{
		authSessionManager: authSessionManager,
	}
}

func (s *initOIDCAuthService) Execute(ctx context.Context, cmd InitOIDCAuthCmd) (*InitOIDCAuthResult, error) {
	// Create auth session
	sessionResult, err := s.authSessionManager.Create(ctx, auth.CreateAuthSessionInput{
		PoolID:       cmd.PoolID,
		ProviderID:   cmd.ProviderID,
		ClientID:     cmd.ClientID,
		RedirectURI:  cmd.RedirectURI,
		CodeVerifier: nil,
	})
	if err != nil {
		return nil, err
	}

	return &InitOIDCAuthResult{
		State: sessionResult.State,
		Nonce: sessionResult.Nonce,
	}, nil
}
