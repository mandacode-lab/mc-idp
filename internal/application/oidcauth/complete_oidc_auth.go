package oidcauth

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type CompleteOIDCAuthCmd struct {
	ClientID client.ClientID
	State    string
	Code     string
}

type CompleteOIDCAuthResult struct {
	AccessToken  string
	RefreshToken string
}

type CompleteOIDCAuthService interface {
	Execute(ctx context.Context, cmd CompleteOIDCAuthCmd) (*CompleteOIDCAuthResult, error)
}

type completeOIDCAuthService struct {
	clientRepo   repo.ClientRepository
	providerRepo repo.ProviderRepository
}

func NewCompleteOIDCAuthService(
	clientRepo repo.ClientRepository,
	providerRepo repo.ProviderRepository,
) CompleteOIDCAuthService {
	return &completeOIDCAuthService{
		clientRepo:   clientRepo,
		providerRepo: providerRepo,
	}
}

var _ CompleteOIDCAuthService = (*completeOIDCAuthService)(nil)

func (s *completeOIDCAuthService) Execute(ctx context.Context, cmd CompleteOIDCAuthCmd) (*CompleteOIDCAuthResult, error) {
	// TODO: Implement OIDC auth completion logic
	return &CompleteOIDCAuthResult{}, nil
}
