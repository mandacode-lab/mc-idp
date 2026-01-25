package auth

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type PoolProviderValidatorComponent struct {
	poolProviderRepo repo.PoolProviderRepository
}

func NewPoolProviderValidatorComponent(
	poolProviderRepo repo.PoolProviderRepository,
) *PoolProviderValidatorComponent {
	return &PoolProviderValidatorComponent{
		poolProviderRepo: poolProviderRepo,
	}
}

type ValidatePoolAndProviderInput struct {
	PoolInternalID     pool.PoolInternalID
	ProviderInternalID provider.ProviderInternalID
}

func (c *PoolProviderValidatorComponent) Validate(
	ctx context.Context,
	input ValidatePoolAndProviderInput,
) error {
	poolProvider, err := c.poolProviderRepo.FindByPoolAndProvider(ctx, input.PoolInternalID, input.ProviderInternalID)
	if err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to find pool provider", err)
	}

	if poolProvider == nil {
		return merr.New(merr.ErrNotFound, "pool provider not found", nil)
	}

	if !poolProvider.Enabled() {
		return merr.New(merr.ErrBadRequest, "pool provider is disabled", nil)
	}

	return nil
}

func (c *PoolProviderValidatorComponent) ValidateWithAttr(
	ctx context.Context,
	input ValidatePoolAndProviderInput,
) (*repo.PoolProviderAttributeView, error) {
	poolProviderAttrView, err := c.poolProviderRepo.FindByPoolAndProviderWithAttr(ctx, input.PoolInternalID, input.ProviderInternalID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find pool provider", err)
	}

	if poolProviderAttrView == nil {
		return nil, merr.New(merr.ErrNotFound, "pool provider not found", nil)
	}

	if !poolProviderAttrView.PoolProvider.Enabled() {
		return nil, merr.New(merr.ErrBadRequest, "pool provider is disabled", nil)
	}

	return poolProviderAttrView, nil
}
