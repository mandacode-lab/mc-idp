package poolprovider

import (
	"context"
	"time"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/poolprovider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type AddProviderToPoolCmd struct {
	PoolID            pool.PoolID
	ProviderID        provider.ProviderID
	Enabled           bool
	AttributeMappings []*poolprovider.AttributeMapping
}

type AddProviderToPoolResult struct {
	PoolProvider PoolProviderView
}

type AddProviderToPoolService interface {
	Execute(ctx context.Context, cmd AddProviderToPoolCmd) (*AddProviderToPoolResult, error)
}

type addProviderToPoolService struct {
	poolRepo         repo.PoolRepository
	poolProviderRepo repo.PoolProviderRepository
	providerRepo     repo.ProviderRepository
	txManager        repo.TxManager
}

func NewAddProviderToPoolService(
	poolRepo repo.PoolRepository,
	poolProviderRepo repo.PoolProviderRepository,
	providerRepo repo.ProviderRepository,
	txManager repo.TxManager,
) AddProviderToPoolService {
	return &addProviderToPoolService{
		poolRepo:         poolRepo,
		poolProviderRepo: poolProviderRepo,
		providerRepo:     providerRepo,
		txManager:        txManager,
	}
}

var _ AddProviderToPoolService = (*addProviderToPoolService)(nil)

func (s *addProviderToPoolService) Execute(ctx context.Context, cmd AddProviderToPoolCmd) (*AddProviderToPoolResult, error) {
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

	var createdPoolProvider *poolprovider.PoolProvider

	err = s.txManager.WithTx(ctx, func(tx repo.Tx) error {
		existing, err := s.poolProviderRepo.FindByPoolAndProvider(ctx, poolEntity.InternalID(), providerEntity.InternalID())
		if err != nil {
			return merr.New(merr.ErrInternalServerError, "failed to find pool provider", err)
		}

		if existing != nil {
			return merr.New(merr.ErrConflict, "pool-provider already exists", nil)
		}

		now := time.Now()
		newPoolProvider := poolprovider.NewPoolProvider(
			poolEntity.InternalID(),
			providerEntity.InternalID(),
			cmd.Enabled,
			cmd.AttributeMappings,
			now,
			now,
		)

		if err := s.poolProviderRepo.CreateTx(ctx, tx, newPoolProvider); err != nil {
			return merr.New(merr.ErrInternalServerError, "failed to create pool provider", err)
		}

		createdPoolProvider = newPoolProvider
		return nil
	})

	if err != nil {
		return nil, err
	}

	return &AddProviderToPoolResult{
		PoolProvider: NewPoolProviderFromDomain(createdPoolProvider),
	}, nil
}
