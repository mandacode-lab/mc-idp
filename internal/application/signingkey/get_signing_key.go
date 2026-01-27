package signingkey

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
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

var _ GetSigningKeyService = (*getSigningKeyService)(nil)

func (s *getSigningKeyService) Execute(ctx context.Context, cmd GetSigningKeyCmd) (*GetSigningKeyResult, error) {
	key, err := s.signingKeyRepo.FindByKeyID(ctx, cmd.KeyID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find signing key", err)
	}

	if key == nil {
		return &GetSigningKeyResult{}, nil
	}

	return &GetSigningKeyResult{
		Key: NewSigningKeyFromDomain(key),
	}, nil
}
