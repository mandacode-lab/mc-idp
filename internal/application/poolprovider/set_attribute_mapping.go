package poolprovider

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/poolprovider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type SetAttributeMappingCmd struct {
	PoolID           pool.PoolID
	ProviderID       provider.ProviderID
	AttributeID      attr.AttributeID
	ProviderAttrName poolprovider.ProviderAttributeName
}

type SetAttributeMappingResult struct {
	PoolProvider PoolProviderView
}

type SetAttributeMappingService interface {
	Execute(ctx context.Context, cmd SetAttributeMappingCmd) (*SetAttributeMappingResult, error)
}

type setAttributeMappingService struct {
	poolProviderRepo repo.PoolProviderRepository
	poolRepo         repo.PoolRepository
	providerRepo     repo.ProviderRepository
}

func NewSetAttributeMappingService(
	poolProviderRepo repo.PoolProviderRepository,
	poolRepo repo.PoolRepository,
	providerRepo repo.ProviderRepository,
) SetAttributeMappingService {
	return &setAttributeMappingService{
		poolProviderRepo: poolProviderRepo,
		poolRepo:         poolRepo,
		providerRepo:     providerRepo,
	}
}

var _ SetAttributeMappingService = (*setAttributeMappingService)(nil)

func (s *setAttributeMappingService) Execute(ctx context.Context, cmd SetAttributeMappingCmd) (*SetAttributeMappingResult, error) {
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

	mapping := poolprovider.NewAttributeMapping(
		cmd.AttributeID,
		cmd.ProviderAttrName,
	)

	pp.SetAttributeMapping(mapping)

	if err := s.poolProviderRepo.Update(ctx, pp); err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to update pool provider", err)
	}

	return &SetAttributeMappingResult{
		PoolProvider: NewPoolProviderFromDomain(pp),
	}, nil
}
