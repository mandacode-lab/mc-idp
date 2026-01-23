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
}

func NewRemoveAttributeMappingService(
	poolProviderRepo repo.PoolProviderRepository,
) RemoveAttributeMappingService {
	return &removeAttributeMappingService{
		poolProviderRepo: poolProviderRepo,
	}
}

var _ RemoveAttributeMappingService = (*removeAttributeMappingService)(nil)

func (s *removeAttributeMappingService) Execute(ctx context.Context, cmd RemoveAttributeMappingCmd) (*RemoveAttributeMappingResult, error) {
	pp, err := s.poolProviderRepo.FindByPoolAndProvider(ctx, cmd.PoolID, cmd.ProviderID)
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
