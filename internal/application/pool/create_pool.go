package pool

import (
	"context"
	"time"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/port/rand"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type CreatePoolCmd struct {
	Name        pool.PoolName
	Description pool.PoolDescription
	Issuer      pool.Issuer
}

type CreatePoolResult struct {
	Pool PoolView
}

type CreatePoolService interface {
	Execute(ctx context.Context, cmd CreatePoolCmd) (*CreatePoolResult, error)
}

type createPoolService struct {
	poolRepo repo.PoolRepository
	randGen  rand.Generator
}

func NewCreatePoolService(
	poolRepo repo.PoolRepository,
	randGen rand.Generator,
) CreatePoolService {
	return &createPoolService{
		poolRepo: poolRepo,
		randGen:  randGen,
	}
}

var _ CreatePoolService = (*createPoolService)(nil)

func (s *createPoolService) Execute(ctx context.Context, cmd CreatePoolCmd) (*CreatePoolResult, error) {
	// Generate IDs
	internalIDStr, err := s.randGen.GenerateUUID()
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to generate internal ID", err)
	}

	poolIDStr, err := s.randGen.GenerateUUID()
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to generate pool ID", err)
	}

	now := time.Now()
	internalID := pool.PoolInternalID(internalIDStr)
	publicID := pool.PoolID(poolIDStr)

	newPool := pool.NewPool(
		internalID,
		publicID,
		cmd.Name,
		cmd.Description,
		cmd.Issuer,
		now,
		now,
	)

	if err := s.poolRepo.Create(ctx, newPool); err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to create pool", err)
	}

	return &CreatePoolResult{
		Pool: NewPoolFromDomain(newPool),
	}, nil
}
