package tokenpolicy

import (
	"context"
	"time"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/tokenpolicy"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type UpdateTokenPolicyCmd struct {
	PolicyID  tokenpolicy.TokenPolicyID
	Name      *tokenpolicy.TokenPolicyName
	Audiences *[]tokenpolicy.Audience
	Duration  *time.Duration
}

type UpdateTokenPolicyService interface {
	Execute(ctx context.Context, cmd UpdateTokenPolicyCmd) error
}

type updateTokenPolicyService struct {
	tokenPolicyRepo repo.TokenPolicyRepository
}

func NewUpdateTokenPolicyService(tokenPolicyRepo repo.TokenPolicyRepository) UpdateTokenPolicyService {
	return &updateTokenPolicyService{
		tokenPolicyRepo: tokenPolicyRepo,
	}
}

var _ UpdateTokenPolicyService = (*updateTokenPolicyService)(nil)

func (s *updateTokenPolicyService) Execute(ctx context.Context, cmd UpdateTokenPolicyCmd) error {
	policy, err := s.tokenPolicyRepo.FindByID(ctx, cmd.PolicyID)
	if err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to find token policy", err)
	}
	if policy == nil {
		return merr.New(merr.ErrNotFound, "token policy not found", nil)
	}

	// Update fields if provided
	if cmd.Name != nil {
		policy.SetName(*cmd.Name)
	}
	if cmd.Audiences != nil {
		policy.SetAudiences(*cmd.Audiences)
	}
	if cmd.Duration != nil {
		policy.SetDuration(*cmd.Duration)
	}

	if err := s.tokenPolicyRepo.Update(ctx, policy); err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to update token policy", err)
	}

	return nil
}
