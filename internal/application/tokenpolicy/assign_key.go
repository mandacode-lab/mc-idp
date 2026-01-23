package tokenpolicy

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
	"github.com/mandacode-com/mandacode-idp/internal/domain/tokenpolicy"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type AssignKeyCmd struct {
	PolicyID tokenpolicy.TokenPolicyID
	KeyID    signingkey.KeyID
}

type AssignKeyService interface {
	Execute(ctx context.Context, cmd AssignKeyCmd) error
}

type assignKeyService struct {
	tokenPolicyRepo repo.TokenPolicyRepository
	signingKeyRepo  repo.SigningKeyRepository
}

func NewAssignKeyService(tokenPolicyRepo repo.TokenPolicyRepository, signingKeyRepo repo.SigningKeyRepository) AssignKeyService {
	return &assignKeyService{
		tokenPolicyRepo: tokenPolicyRepo,
		signingKeyRepo:  signingKeyRepo,
	}
}

var _ AssignKeyService = (*assignKeyService)(nil)

func (s *assignKeyService) Execute(ctx context.Context, cmd AssignKeyCmd) error {
	// Verify token policy exists
	policy, err := s.tokenPolicyRepo.FindByID(ctx, cmd.PolicyID)
	if err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to find token policy", err)
	}
	if policy == nil {
		return merr.New(merr.ErrNotFound, "token policy not found", nil)
	}

	// Verify signing key exists
	key, err := s.signingKeyRepo.Find(ctx, cmd.KeyID)
	if err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to find signing key", err)
	}
	if key == nil {
		return merr.New(merr.ErrNotFound, "signing key not found", nil)
	}

	// Verify key can sign
	if !key.CanSign() {
		return merr.New(merr.ErrBadRequest, "signing key cannot be used for signing", nil)
	}

	// Assign key to policy
	policy.SetCurrentKeyID(cmd.KeyID)

	if err := s.tokenPolicyRepo.Update(ctx, policy); err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to update token policy", err)
	}

	return nil
}
