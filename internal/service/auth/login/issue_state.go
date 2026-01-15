package login

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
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
	provider, err := s.providerRepo.FindByNameAndPoolID(ctx, providerName, pool.ID())
	if err != nil {
		return nil, err
	}
	// Issue state and save
	state, err := s.stateManager.Issue(ctx, provider.ID())
	if err != nil {
		return nil, err
	}

	return &IssueStateResult{
		State: state,
	}, nil
}
