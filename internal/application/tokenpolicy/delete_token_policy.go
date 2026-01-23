package tokenpolicy

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/tokenpolicy"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type DeleteTokenPolicyCmd struct {
	PolicyID tokenpolicy.TokenPolicyID
}

type DeleteTokenPolicyService interface {
	Execute(ctx context.Context, cmd DeleteTokenPolicyCmd) error
}

type deleteTokenPolicyService struct {
	tokenPolicyRepo repo.TokenPolicyRepository
}

func NewDeleteTokenPolicyService(tokenPolicyRepo repo.TokenPolicyRepository) DeleteTokenPolicyService {
	return &deleteTokenPolicyService{
		tokenPolicyRepo: tokenPolicyRepo,
	}
}

var _ DeleteTokenPolicyService = (*deleteTokenPolicyService)(nil)

func (s *deleteTokenPolicyService) Execute(ctx context.Context, cmd DeleteTokenPolicyCmd) error {
	if err := s.tokenPolicyRepo.Delete(ctx, cmd.PolicyID); err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to delete token policy", err)
	}

	return nil
}
