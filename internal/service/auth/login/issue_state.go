package login

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/port/state"
)

type IssueStateInput struct {
	ClientID     string
	ProviderName string
}

type IssueStateResult struct {
	State string
}

func (s *service) IssueState(ctx context.Context, input *IssueStateInput) (*IssueStateResult, error) {
	// Find the client by ClientID
	clientID := client.NewClientID(input.ClientID)
	client, err := s.clientRepo.FindByClientID(ctx, clientID)
	if err != nil {
		return nil, err
	}
	// Find user pool
	poolID := client.PoolID()
	pool, err := s.poolRepo.FindByID(ctx, poolID)
	if err != nil {
		return nil, err
	}
	// Find provider by name within the pool
	providerName := provider.NewProviderName(input.ProviderName)
	targetProvider, err := s.providerRepo.FindByNameAndPoolID(ctx, providerName, pool.ID())
	if err != nil {
		return nil, err
	}
	// Issue state and save
	tx := &state.LoginTransaction{
		ProviderID: targetProvider.ID(),
		PoolID:     pool.ID(),
		ClientID:   client.ClientID(),
	}
	switch targetProvider.Provider() {
	case provider.AuthProviderTypeOIDC:
		// Add OIDC specific transaction details if needed
		oidc, err := s.oidcRepo.FindByProviderID(ctx, targetProvider.ID())
		if err != nil {
			return nil, err
		}
		oidcTx := &state.OIDCLoginTransaction{
			OIDCClientID: oidc.ClientID(),
			RedirectURI:  oidc.RedirectURL(),
		}
		tx.OIDC = oidcTx
	}

	state, err := s.stateManager.Issue(ctx, tx)
	if err != nil {
		return nil, err
	}

	return &IssueStateResult{
		State: state,
	}, nil
}
