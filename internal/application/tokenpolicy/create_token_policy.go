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
}

func NewCreateTokenPolicyService(tokenPolicyRepo repo.TokenPolicyRepository) CreateTokenPolicyService {
	return &createTokenPolicyService{
		tokenPolicyRepo: tokenPolicyRepo,
	}
}

var _ CreateTokenPolicyService = (*createTokenPolicyService)(nil)

func (s *createTokenPolicyService) Execute(ctx context.Context, cmd CreateTokenPolicyCmd) (*CreateTokenPolicyResult, error) {
	now := time.Now()

	id := tokenpolicy.TokenPolicyID(ulid.Make().String())

	policy := tokenpolicy.NewTokenPolicy(
		id,
		cmd.PoolID,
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
		PolicyID: id,
	}, nil
}
