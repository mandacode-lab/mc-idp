package login

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/port/state"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

func (s *Service) IssueState(ctx context.Context, input service.IssueStateCmd) (*service.IssueStateResult, error) {
	// Find the client by ClientID
	cl, err := s.clientRepo.FindByClientID(ctx, input.ClientID)
	if err != nil {
		return nil, err
	}
	// Find user pool
	poolID := cl.PoolID()
	pool, err := s.poolRepo.FindByID(ctx, poolID)
	if err != nil {
		return nil, err
	}
	// Find provider by name within the pool
	targetProvider, err := s.providerRepo.FindByNameAndPoolID(ctx, input.ProviderName, pool.ID())
	if err != nil {
		return nil, err
	}
	// Issue state and save
	tx := &state.LoginTransaction{
		ProviderID: targetProvider.ID(),
		PoolID:     pool.ID(),
		ClientID:   cl.ClientID(),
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

	stateStr, err := s.stateManager.Issue(ctx, tx)
	if err != nil {
		return nil, err
	}

	return &service.IssueStateResult{
		State: stateStr,
	}, nil
}
