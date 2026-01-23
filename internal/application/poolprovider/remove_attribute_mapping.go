package poolprovider

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type RemoveAttributeMappingCmd struct {
	PoolID      pool.PoolID
	ProviderID  provider.ProviderID
	AttributeID attr.AttributeID
}

type RemoveAttributeMappingResult struct {
	PoolProvider PoolProviderView
}

type RemoveAttributeMappingService interface {
	Execute(ctx context.Context, cmd RemoveAttributeMappingCmd) (*RemoveAttributeMappingResult, error)
}

type removeAttributeMappingService struct {
	poolProviderRepo repo.PoolProviderRepository
	poolRepo         repo.PoolRepository
	providerRepo     repo.ProviderRepository
}

func NewRemoveAttributeMappingService(
	poolProviderRepo repo.PoolProviderRepository,
	poolRepo repo.PoolRepository,
	providerRepo repo.ProviderRepository,
) RemoveAttributeMappingService {
	return &removeAttributeMappingService{
		poolProviderRepo: poolProviderRepo,
		poolRepo:         poolRepo,
		providerRepo:     providerRepo,
	}
}

var _ RemoveAttributeMappingService = (*removeAttributeMappingService)(nil)

func (s *removeAttributeMappingService) Execute(ctx context.Context, cmd RemoveAttributeMappingCmd) (*RemoveAttributeMappingResult, error) {
	// Find pool and provider by public IDs to get internal IDs
	poolEntity, err := s.poolRepo.FindByPoolID(ctx, cmd.PoolID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find pool", err)
	}
	if poolEntity == nil {
		return nil, merr.New(merr.ErrNotFound, "pool not found", nil)
	}

	providerEntity, err := s.providerRepo.FindByProviderID(ctx, cmd.ProviderID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find provider", err)
	}
	if providerEntity == nil {
		return nil, merr.New(merr.ErrNotFound, "provider not found", nil)
	}

	pp, err := s.poolProviderRepo.FindByPoolAndProvider(ctx, poolEntity.InternalID(), providerEntity.InternalID())
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find pool provider", err)
	}

	if pp == nil {
		return nil, merr.New(merr.ErrNotFound, "pool-provider not found", nil)
	}

	pp.RemoveAttributeMapping(cmd.AttributeID)

	if err := s.poolProviderRepo.Update(ctx, pp); err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to update pool provider", err)
	}

	return &RemoveAttributeMappingResult{
		PoolProvider: NewPoolProviderFromDomain(pp),
	}, nil
}
