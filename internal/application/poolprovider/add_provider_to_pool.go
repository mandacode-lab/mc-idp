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
	_, err := s.poolRepo.FindByID(ctx, cmd.PoolID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find pool", err)
	}

	_, err = s.providerRepo.FindByID(ctx, cmd.ProviderID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find provider", err)
	}

	var createdPoolProvider *poolprovider.PoolProvider

	err = s.txManager.WithTx(ctx, func(tx repo.Tx) error {
		existing, err := s.poolProviderRepo.FindByPoolAndProvider(ctx, cmd.PoolID, cmd.ProviderID)
		if err != nil {
			return merr.New(merr.ErrInternalServerError, "failed to find pool provider", err)
		}

		if existing != nil {
			return merr.New(merr.ErrConflict, "pool-provider already exists", nil)
		}

		now := time.Now()
		newPoolProvider := poolprovider.NewPoolProvider(
			cmd.PoolID,
			cmd.ProviderID,
			cmd.Enabled,
			cmd.AttributeMappings,
			now,
			now,
		)

		if err := s.poolProviderRepo.CreateWithTx(ctx, tx, newPoolProvider); err != nil {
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
