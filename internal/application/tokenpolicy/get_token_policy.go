package tokenpolicy

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/tokenpolicy"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type GetTokenPolicyCmd struct {
	PolicyID tokenpolicy.TokenPolicyID
}

type GetTokenPolicyResult struct {
	Policy TokenPolicyView
}

type GetTokenPolicyService interface {
	Execute(ctx context.Context, cmd GetTokenPolicyCmd) (*GetTokenPolicyResult, error)
}

type getTokenPolicyService struct {
	tokenPolicyRepo repo.TokenPolicyRepository
	poolRepo        repo.PoolRepository
}

func NewGetTokenPolicyService(
	tokenPolicyRepo repo.TokenPolicyRepository,
	poolRepo repo.PoolRepository,
) GetTokenPolicyService {
	return &getTokenPolicyService{
		tokenPolicyRepo: tokenPolicyRepo,
		poolRepo:        poolRepo,
	}
}

func (s *getTokenPolicyService) Execute(ctx context.Context, cmd GetTokenPolicyCmd) (*GetTokenPolicyResult, error) {
	fullPolicy, err := s.tokenPolicyRepo.FindFullByID(ctx, cmd.PolicyID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find token policy", err)
	}

	if fullPolicy == nil {
		return nil, merr.New(merr.ErrNotFound, "token policy not found", nil)
	}

	// Find pool to get public PoolID
	poolEntity, err := s.poolRepo.FindByID(ctx, fullPolicy.TokenPolicy.PoolID())
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find pool", err)
	}
	if poolEntity == nil {
		return nil, merr.New(merr.ErrNotFound, "pool not found", nil)
	}

	return &GetTokenPolicyResult{
		Policy: NewTokenPolicyFromDomain(fullPolicy.TokenPolicy, poolEntity.PoolID().String()),
	}, nil
}
