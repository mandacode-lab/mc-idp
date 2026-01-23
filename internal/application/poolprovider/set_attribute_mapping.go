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
}

func NewSetAttributeMappingService(
	poolProviderRepo repo.PoolProviderRepository,
) SetAttributeMappingService {
	return &setAttributeMappingService{
		poolProviderRepo: poolProviderRepo,
	}
}

var _ SetAttributeMappingService = (*setAttributeMappingService)(nil)

func (s *setAttributeMappingService) Execute(ctx context.Context, cmd SetAttributeMappingCmd) (*SetAttributeMappingResult, error) {
	pp, err := s.poolProviderRepo.FindByPoolAndProvider(ctx, cmd.PoolID, cmd.ProviderID)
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
