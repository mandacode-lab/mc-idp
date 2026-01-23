package signingkey

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type GetActiveSigningKeyCmd struct {
	PoolID pool.PoolID
}

type GetActiveSigningKeyResult struct {
	Key SigningKeyView
}

type GetActiveSigningKeyService interface {
	Execute(ctx context.Context, cmd GetActiveSigningKeyCmd) (*GetActiveSigningKeyResult, error)
}

type getActiveSigningKeyService struct {
	signingKeyRepo repo.SigningKeyRepository
}

func NewGetActiveSigningKeyService(signingKeyRepo repo.SigningKeyRepository) GetActiveSigningKeyService {
	return &getActiveSigningKeyService{
		signingKeyRepo: signingKeyRepo,
	}
}

var _ GetActiveSigningKeyService = (*getActiveSigningKeyService)(nil)

func (s *getActiveSigningKeyService) Execute(ctx context.Context, cmd GetActiveSigningKeyCmd) (*GetActiveSigningKeyResult, error) {
	key, err := s.signingKeyRepo.FindActiveByPoolID(ctx, cmd.PoolID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find active signing key", err)
	}

	if key == nil {
		return &GetActiveSigningKeyResult{}, nil
	}

	return &GetActiveSigningKeyResult{
		Key: NewSigningKeyFromDomain(key),
	}, nil
}
