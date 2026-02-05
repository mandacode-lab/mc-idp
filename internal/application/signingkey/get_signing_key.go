package signingkey

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-lab/mc-idp/internal/domain/signingkey"
	"github.com/mandacode-lab/mc-idp/internal/port/repo"
)

type GetSigningKeyCmd struct {
	KeyID signingkey.KeyID
}

type GetSigningKeyResult struct {
	Key SigningKeyView
}

type GetSigningKeyService interface {
	Execute(ctx context.Context, cmd GetSigningKeyCmd) (*GetSigningKeyResult, error)
}

type getSigningKeyService struct {
	signingKeyRepo repo.SigningKeyRepository
}

func NewGetSigningKeyService(signingKeyRepo repo.SigningKeyRepository) GetSigningKeyService {
	return &getSigningKeyService{
		signingKeyRepo: signingKeyRepo,
	}
}

func (s *getSigningKeyService) Execute(ctx context.Context, cmd GetSigningKeyCmd) (*GetSigningKeyResult, error) {
	key, err := s.signingKeyRepo.FindByKeyID(ctx, cmd.KeyID)
	if err != nil {
		return nil, merr.New(merr.ErrInternal, "failed to find signing key", err)
	}

	if key == nil {
		return nil, merr.New(merr.ErrNotFound, "signing key not found", nil)
	}

	return &GetSigningKeyResult{
		Key: NewSigningKeyFromDomain(key),
	}, nil
}
