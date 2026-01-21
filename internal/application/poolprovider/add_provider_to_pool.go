package poolprovider

import (
	"context"
	"time"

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
		return nil, err
	}

	_, err = s.providerRepo.FindByID(ctx, cmd.ProviderID)
	if err != nil {
		return nil, err
	}

	var createdPoolProvider *poolprovider.PoolProvider

	err = s.txManager.WithTx(ctx, func(tx repo.Tx) error {
		existing, err := s.poolProviderRepo.FindByPoolAndProvider(ctx, cmd.PoolID, cmd.ProviderID)
		if err != nil {
			return err
		}

		if existing != nil {
			return ErrAlreadyExists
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
			return err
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
