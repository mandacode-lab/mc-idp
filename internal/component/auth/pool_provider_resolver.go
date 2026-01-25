package auth

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type PoolProviderResolverComponent struct {
	poolRepo     repo.PoolRepository
	providerRepo repo.ProviderRepository
}

func NewPoolProviderResolverComponent(
	poolRepo repo.PoolRepository,
	providerRepo repo.ProviderRepository,
) *PoolProviderResolverComponent {
	return &PoolProviderResolverComponent{
		poolRepo:     poolRepo,
		providerRepo: providerRepo,
	}
}

type ResolvePoolAndProviderInput struct {
	PoolID     pool.PoolID
	ProviderID provider.ProviderID
}

type ResolvePoolAndProviderResult struct {
	Pool             *pool.Pool
	Provider         *provider.Provider
	PoolInternal     pool.PoolInternalID
	ProviderInternal provider.ProviderInternalID
}

func (c *PoolProviderResolverComponent) Resolve(
	ctx context.Context,
	input ResolvePoolAndProviderInput,
) (*ResolvePoolAndProviderResult, error) {
	// Convert public IDs to internal IDs
	pl, err := c.poolRepo.FindByPoolID(ctx, input.PoolID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find pool", err)
	}
	if pl == nil {
		return nil, merr.New(merr.ErrNotFound, "pool not found", nil)
	}

	prov, err := c.providerRepo.FindByProviderID(ctx, input.ProviderID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find provider", err)
	}
	if prov == nil {
		return nil, merr.New(merr.ErrNotFound, "provider not found", nil)
	}

	return &ResolvePoolAndProviderResult{
		Pool:             pl,
		Provider:         prov,
		PoolInternal:     pl.InternalID(),
		ProviderInternal: prov.InternalID(),
	}, nil
}
