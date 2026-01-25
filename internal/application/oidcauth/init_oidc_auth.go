package oidcauth

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/component/auth"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type InitOIDCAuthCmd struct {
	ClientID     client.ClientID
	PoolID       pool.PoolID
	ProviderID   provider.ProviderID
	CodeVerifier *string
	RedirectURI  provider.RedirectURI
}

type InitOIDCAuthResult struct {
	State string
	Nonce string
}

type InitOIDCAuthService interface {
	Execute(ctx context.Context, cmd InitOIDCAuthCmd) (*InitOIDCAuthResult, error)
}

type initOIDCAuthService struct {
	poolProviderResolver  *auth.PoolProviderResolverComponent
	poolProviderValidator *auth.PoolProviderValidatorComponent
	authSessionManager    *auth.AuthSessionManagerComponent
}

func NewInitOIDCAuthService(
	poolProviderResolver *auth.PoolProviderResolverComponent,
	poolProviderValidator *auth.PoolProviderValidatorComponent,
	authSessionManager *auth.AuthSessionManagerComponent,
) InitOIDCAuthService {
	return &initOIDCAuthService{
		poolProviderResolver:  poolProviderResolver,
		poolProviderValidator: poolProviderValidator,
		authSessionManager:    authSessionManager,
	}
}

var _ InitOIDCAuthService = (*initOIDCAuthService)(nil)

func (s *initOIDCAuthService) Execute(ctx context.Context, cmd InitOIDCAuthCmd) (*InitOIDCAuthResult, error) {
	// Resolve pool and provider
	resolveResult, err := s.poolProviderResolver.Resolve(ctx, auth.ResolvePoolAndProviderInput{
		PoolID:     cmd.PoolID,
		ProviderID: cmd.ProviderID,
	})
	if err != nil {
		return nil, err
	}

	// Validate pool provider
	if err := s.poolProviderValidator.Validate(ctx, auth.ValidatePoolAndProviderInput{
		PoolInternalID:     resolveResult.PoolInternal,
		ProviderInternalID: resolveResult.ProviderInternal,
	}); err != nil {
		return nil, err
	}

	// Create auth session
	sessionResult, err := s.authSessionManager.Create(ctx, auth.CreateAuthSessionInput{
		PoolID:       cmd.PoolID,
		ProviderID:   cmd.ProviderID,
		ClientID:     cmd.ClientID,
		RedirectURI:  cmd.RedirectURI,
		CodeVerifier: cmd.CodeVerifier,
	})
	if err != nil {
		return nil, err
	}

	return &InitOIDCAuthResult{
		State: sessionResult.State,
		Nonce: sessionResult.Nonce,
	}, nil
}
