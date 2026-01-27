package poolprovider

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type UpdatePoolProviderCmd struct {
	PoolID     pool.PoolID
	ProviderID provider.ProviderID
	Enabled    *bool // Pointer to allow partial updates
}

type UpdatePoolProviderResult struct {
	PoolProvider PoolProviderView
}

type UpdatePoolProviderService interface {
	Execute(ctx context.Context, cmd UpdatePoolProviderCmd) (*UpdatePoolProviderResult, error)
}

type updatePoolProviderService struct {
	poolRepo         repo.PoolRepository
	poolProviderRepo repo.PoolProviderRepository
	providerRepo     repo.ProviderRepository
}

func NewUpdatePoolProviderService(
	poolRepo repo.PoolRepository,
	poolProviderRepo repo.PoolProviderRepository,
	providerRepo repo.ProviderRepository,
) UpdatePoolProviderService {
	return &updatePoolProviderService{
		poolRepo:         poolRepo,
		poolProviderRepo: poolProviderRepo,
		providerRepo:     providerRepo,
	}
}

var _ UpdatePoolProviderService = (*updatePoolProviderService)(nil)

func (s *updatePoolProviderService) Execute(ctx context.Context, cmd UpdatePoolProviderCmd) (*UpdatePoolProviderResult, error) {
	// Find pool provider using public IDs directly
	pp, err := s.poolProviderRepo.FindByPoolAndProvider(ctx, cmd.PoolID, cmd.ProviderID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find pool provider", err)
	}
	if pp == nil {
		return nil, merr.New(merr.ErrNotFound, "pool provider not found", nil)
	}

	// Update enabled if provided
	if cmd.Enabled != nil {
		pp.UpdateEnabled(*cmd.Enabled)
	}

	// Save changes
	if err := s.poolProviderRepo.Update(ctx, pp); err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to update pool provider", err)
	}

	return &UpdatePoolProviderResult{
		PoolProvider: NewPoolProviderView(pp, cmd.PoolID, cmd.ProviderID),
	}, nil
}
