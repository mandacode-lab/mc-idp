package tokenpolicy

import (
	"context"
	"time"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/tokenpolicy"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
	"github.com/oklog/ulid/v2"
)

type CreateTokenPolicyCmd struct {
	PoolID    pool.PoolID
	Name      tokenpolicy.TokenPolicyName
	TokenType tokenpolicy.TokenType
	Audiences []tokenpolicy.Audience
	Duration  time.Duration
}

type CreateTokenPolicyResult struct {
	PolicyID tokenpolicy.TokenPolicyID
}

type CreateTokenPolicyService interface {
	Execute(ctx context.Context, cmd CreateTokenPolicyCmd) (*CreateTokenPolicyResult, error)
}

type createTokenPolicyService struct {
	tokenPolicyRepo repo.TokenPolicyRepository
	poolRepo        repo.PoolRepository
}

func NewCreateTokenPolicyService(tokenPolicyRepo repo.TokenPolicyRepository, poolRepo repo.PoolRepository) CreateTokenPolicyService {
	return &createTokenPolicyService{
		tokenPolicyRepo: tokenPolicyRepo,
		poolRepo:        poolRepo,
	}
}

var _ CreateTokenPolicyService = (*createTokenPolicyService)(nil)

func (s *createTokenPolicyService) Execute(ctx context.Context, cmd CreateTokenPolicyCmd) (*CreateTokenPolicyResult, error) {
	// Find pool by public ID to get internal ID
	poolEntity, err := s.poolRepo.FindByPoolID(ctx, cmd.PoolID)
	if err != nil {
		return nil, merr.New(merr.ErrNotFound, "pool not found", err)
	}
	if poolEntity == nil {
		return nil, merr.New(merr.ErrNotFound, "pool not found", nil)
	}

	now := time.Now()

	internalID, err := tokenpolicy.NewTokenPolicyInternalID(ulid.Make().String())
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to create token policy internal ID", err)
	}
	policyID, err := tokenpolicy.NewTokenPolicyID(ulid.Make().String())
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to create token policy ID", err)
	}

	policy := tokenpolicy.NewTokenPolicy(
		internalID,
		policyID,
		poolEntity.InternalID(),
		cmd.Name,
		cmd.TokenType,
		cmd.Audiences,
		cmd.Duration,
		now,
		now,
	)

	if err := s.tokenPolicyRepo.Create(ctx, policy); err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to create token policy", err)
	}

	return &CreateTokenPolicyResult{
		PolicyID: policyID,
	}, nil
}
